package server

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/dharbuzov/tmsg/internal/commands"
	"github.com/dharbuzov/tmsg/internal/logging"
)

// New creates a server with initial state.
func New(cfg Config) *Server {
	st := &State{
		Clients: make(map[string]*ClientSession),
		Rooms:   make(map[string]*Room),
		Pending: make(map[string]map[string]bool),
	}

	logger := cfg.Logger
	if logger == nil {
		logger = logging.New("server")
	}

	return &Server{cfg: cfg, state: st, log: logger}
}

// Run starts listening and blocks until shutdown.
func (s *Server) Run() error {
	if s.cfg.Addr == "" {
		return errors.New("server address is required")
	}

	ln, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	fmt.Println("WIPE relay listening on " + s.cfg.Addr)
	s.log.Printf("listening on %s", s.cfg.Addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Temporary() {
				continue
			}
			return err
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	session := s.newSession(conn)
	s.addClient(session)
	s.log.Printf("connect id=%s addr=%s nick=%s", session.ID, conn.RemoteAddr().String(), session.Nickname)
	s.sendLine(session, "[SYS] WIPE relay ready. Type /help for commands.")

	go s.writeLoop(session)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if logging.DevMode() {
			s.log.Printf("proto=rx line=%q", line)
		}
		if err := s.handleLine(session, line); err != nil {
			s.sendLine(session, "ERR "+err.Error())
		}
	}

	s.disconnect(session)
}

func (s *Server) handleLine(session *ClientSession, line string) error {
	cmd, err := commands.ParseLine(line)
	if err != nil {
		return err
	}

	if logging.DevMode() {
		s.log.Printf("proto=cmd type=%s args=%q", cmd.Type, cmd.Args)
	}

	switch cmd.Type {
	case commands.CommandHelp:
		s.log.Printf("intent=help id=%s", session.ID)
		s.sendLine(session, helpText())
	case commands.CommandList:
		s.log.Printf("intent=list id=%s", session.ID)
		s.sendLine(session, s.listRooms())
	case commands.CommandJoin:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /join <room>")
		}
		room := strings.TrimSpace(cmd.Args[0])
		s.log.Printf("intent=join id=%s room=%s", session.ID, room)
		s.joinRoom(session, room)
		s.sendLine(session, "OK joined "+room)
	case commands.CommandWho:
		s.log.Printf("intent=who id=%s room=%s", session.ID, session.CurrentRoom)
		s.sendLine(session, s.listRoomMembers(session))
	case commands.CommandMsg:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /msg <text>")
		}
		s.log.Printf("intent=msg id=%s room=%s", session.ID, session.CurrentRoom)
		if handled := s.handleDirectMessage(session, cmd.Args[0]); handled {
			return nil
		}
		return s.broadcastMessage(session, cmd.Args[0])
	case commands.CommandQuit:
		s.log.Printf("intent=quit id=%s", session.ID)
		s.sendLine(session, "Bye.")
		s.disconnect(session)
	case commands.CommandNick:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /nick <name>")
		}
		nick := strings.TrimSpace(cmd.Args[0])
		s.log.Printf("intent=nick id=%s nick=%s", session.ID, nick)
		s.setNickname(session, nick)
		s.sendLine(session, "OK nickname set to "+session.Nickname)
	case commands.CommandStatus:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /status <value>")
		}
		status := strings.TrimSpace(cmd.Args[0])
		s.log.Printf("intent=status id=%s status=%s", session.ID, status)
		s.setStatus(session, status)
		if session.CurrentRoom != "" {
			s.broadcastSystem(session.CurrentRoom, session.Nickname+" is now "+status)
		}
	case commands.CommandDirect:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /direct <nickname>")
		}
		targetNick := strings.TrimSpace(cmd.Args[0])
		if targetNick == session.Nickname {
			s.sendLine(session, "cannot direct yourself")
			return nil
		}
		target := s.findClientByNickname(targetNick)
		if target == nil {
			s.sendLine(session, "user "+targetNick+" not found")
			return nil
		}
		s.addPending(session.ID, target.ID)
		s.sendLine(target, session.Nickname+" wants to start a direct conversation with you")
		s.sendLine(session, "direct request sent to "+targetNick)
	case commands.CommandAccept:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /accept <nickname>")
		}
		targetNick := strings.TrimSpace(cmd.Args[0])
		if targetNick == session.Nickname {
			s.sendLine(session, "cannot accept yourself")
			return nil
		}
		target := s.findClientByNickname(targetNick)
		if target == nil || !s.hasPending(target.ID, session.ID) {
			s.sendLine(session, "no pending direct request from "+targetNick)
			return nil
		}
		s.removePending(target.ID, session.ID)
		s.sendLine(target, session.Nickname+" accepted your direct request")
		s.sendLine(session, "you accepted the direct request from "+targetNick)
	case commands.CommandIgnore:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /ignore <nickname>")
		}
		targetNick := strings.TrimSpace(cmd.Args[0])
		if targetNick == session.Nickname {
			s.sendLine(session, "cannot ignore yourself")
			return nil
		}
		target := s.findClientByNickname(targetNick)
		if target == nil || !s.hasPending(target.ID, session.ID) {
			s.sendLine(session, "no pending direct request from "+targetNick)
			return nil
		}
		s.removePending(target.ID, session.ID)
		s.sendLine(target, session.Nickname+" ignored your direct request")
		s.sendLine(session, "you ignored the direct request from "+targetNick)
	case commands.CommandPanic:
		s.handlePanic(session)
	default:
		return errors.New("unsupported command")
	}

	return nil
}

func (s *Server) newSession(conn net.Conn) *ClientSession {
	id := atomic.AddInt64(&s.state.NextID, 1)
	sid := strconv.FormatInt(id, 10)

	return &ClientSession{
		ID:       sid,
		Conn:     conn,
		Nickname: "user" + sid,
		Outbound: make(chan string, s.cfg.OutboundBuffer),
	}
}

func (s *Server) addClient(session *ClientSession) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.Clients[session.ID] = session
}

func (s *Server) removeClient(session *ClientSession) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	delete(s.state.Clients, session.ID)
}

func (s *Server) joinRoom(session *ClientSession, roomName string) {
	s.state.mu.Lock()
	prevRoom := session.CurrentRoom
	if session.CurrentRoom != "" {
		if room, ok := s.state.Rooms[session.CurrentRoom]; ok {
			delete(room.Members, session.ID)
			if len(room.Members) == 0 {
				delete(s.state.Rooms, room.Name)
			}
		}
	}

	room, ok := s.state.Rooms[roomName]
	if !ok {
		room = &Room{
			Name:    roomName,
			Members: make(map[string]*ClientSession),
		}
		s.state.Rooms[roomName] = room
	}

	room.Members[session.ID] = session
	session.CurrentRoom = roomName
	if logging.DevMode() {
		s.log.Printf("action=joined id=%s room=%s", session.ID, roomName)
	}
	s.state.mu.Unlock()

	if prevRoom != "" && prevRoom != roomName {
		s.broadcastSystem(prevRoom, session.Nickname+" left the room")
	}
	s.broadcastSystem(roomName, session.Nickname+" joined the room")
	if session.Status != "" {
		s.broadcastSystem(roomName, session.Nickname+" is "+session.Status)
	}
}

func (s *Server) listRooms() string {
	s.state.mu.RLock()
	defer s.state.mu.RUnlock()

	if len(s.state.Rooms) == 0 {
		return "No rooms."
	}

	names := make([]string, 0, len(s.state.Rooms))
	for name := range s.state.Rooms {
		names = append(names, name)
	}
	return "Rooms: " + strings.Join(names, ", ")
}

func (s *Server) listRoomMembers(session *ClientSession) string {
	if session.CurrentRoom == "" {
		return "You are not in a room."
	}

	s.state.mu.RLock()
	defer s.state.mu.RUnlock()

	room, ok := s.state.Rooms[session.CurrentRoom]
	if !ok || len(room.Members) == 0 {
		return "No users in room."
	}

	names := make([]string, 0, len(room.Members))
	for _, member := range room.Members {
		names = append(names, member.Nickname)
	}
	return "Users: " + strings.Join(names, ", ")
}

func (s *Server) broadcastMessage(session *ClientSession, text string) error {
	if session.CurrentRoom == "" {
		return errors.New("join a room first with /join <room>")
	}

	msg := commands.Message{
		Room:   session.CurrentRoom,
		Sender: session.Nickname,
		Text:   text,
	}
	line := commands.FormatMessage(msg)

	s.state.mu.RLock()
	room, ok := s.state.Rooms[session.CurrentRoom]
	if !ok {
		s.state.mu.RUnlock()
		return errors.New("room not found")
	}

	members := make([]*ClientSession, 0, len(room.Members))
	for _, member := range room.Members {
		members = append(members, member)
	}
	s.state.mu.RUnlock()

	for _, member := range members {
		s.sendLine(member, line)
	}

	if logging.DevMode() {
		s.log.Printf("action=broadcast id=%s room=%s size=%d", session.ID, session.CurrentRoom, len(members))
	}
	return nil
}

func (s *Server) handleDirectMessage(session *ClientSession, text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "@") {
		return false
	}

	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return false
	}
	targetToken := fields[0]
	if len(targetToken) < 2 {
		return false
	}

	targetNick := strings.TrimPrefix(targetToken, "@")
	body := strings.TrimSpace(strings.TrimPrefix(trimmed, targetToken))
	if body == "" {
		body = ""
	}

	target := s.findClientByNickname(targetNick)
	if target == nil {
		s.sendLine(session, "user "+targetNick+" not found")
		return true
	}

	s.sendLine(session, "[dm -> "+targetNick+"] "+body)
	if target.ID != session.ID {
		s.sendLine(target, "[dm <- "+session.Nickname+"] "+body)
	}
	if logging.DevMode() {
		s.log.Printf("action=dm from=%s to=%s", session.ID, target.ID)
	}
	return true
}

func (s *Server) findClientByNickname(nick string) *ClientSession {
	s.state.mu.RLock()
	defer s.state.mu.RUnlock()
	for _, client := range s.state.Clients {
		if client.Nickname == nick {
			return client
		}
	}
	return nil
}

func (s *Server) sendLine(session *ClientSession, line string) {
	if atomic.LoadInt32(&session.Closed) == 1 {
		return
	}
	if logging.DevMode() {
		s.log.Printf("proto=tx line=%q", line)
	}
	select {
	case session.Outbound <- line:
	default:
		s.disconnect(session)
	}
}

func (s *Server) writeLoop(session *ClientSession) {
	writer := bufio.NewWriter(session.Conn)
	for line := range session.Outbound {
		_, err := fmt.Fprintln(writer, line)
		if err != nil {
			break
		}
		if err := writer.Flush(); err != nil {
			break
		}
	}

	s.disconnect(session)
}

func (s *Server) setNickname(session *ClientSession, nick string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	session.Nickname = nick
}

func (s *Server) setStatus(session *ClientSession, status string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	session.Status = status
}

func (s *Server) disconnect(session *ClientSession) {
	session.CloseOnce.Do(func() {
		s.log.Printf("disconnect id=%s", session.ID)
		atomic.StoreInt32(&session.Closed, 1)
		s.removeClient(session)
		s.clearPending(session.ID)
		s.leaveRoom(session)
		close(session.Outbound)
		_ = session.Conn.Close()
	})
}

func (s *Server) leaveRoom(session *ClientSession) {
	s.state.mu.Lock()
	if session.CurrentRoom == "" {
		s.state.mu.Unlock()
		return
	}
	roomName := session.CurrentRoom
	room, ok := s.state.Rooms[roomName]
	if ok {
		delete(room.Members, session.ID)
		if len(room.Members) == 0 {
			delete(s.state.Rooms, room.Name)
		}
	}
	session.CurrentRoom = ""
	s.state.mu.Unlock()

	s.broadcastSystem(roomName, session.Nickname+" left the room")
}

func (s *Server) broadcastSystem(roomName string, text string) {
	if roomName == "" {
		return
	}
	msg := commands.Message{
		Room:   roomName,
		Sender: "system",
		Text:   text,
	}
	line := commands.FormatMessage(msg)
	size := s.broadcastToRoom(roomName, line)
	if size > 0 && logging.DevMode() {
		s.log.Printf("action=system room=%s size=%d text=%s", roomName, size, text)
	}
}

func (s *Server) broadcastToRoom(roomName string, line string) int {
	s.state.mu.RLock()
	room, ok := s.state.Rooms[roomName]
	if !ok {
		s.state.mu.RUnlock()
		return 0
	}

	members := make([]*ClientSession, 0, len(room.Members))
	for _, member := range room.Members {
		members = append(members, member)
	}
	s.state.mu.RUnlock()

	for _, member := range members {
		s.sendLine(member, line)
	}
	return len(members)
}

func helpText() string {
	return strings.Join([]string{
		"Commands:",
		"/help - show this help",
		"/list - list rooms",
		"/join <room> - join or create a room",
		"/who - list users in current room",
		"/msg <text> - send message to current room",
		"/nick <name> - change nickname",
		"/status <value> - set presence status",
		"/direct <nickname> - request a direct conversation",
		"/accept <nickname> - accept a direct request",
		"/ignore <nickname> - ignore a direct request",
		"/panic - wipe state and disconnect",
		"/quit - disconnect",
	}, "\n")
}

func (s *Server) handlePanic(session *ClientSession) {
	s.log.Printf("intent=panic id=%s", session.ID)
	s.clearStatus(session)
	s.clearPending(session.ID)
	s.sendLine(session, "[PANIC] state wiped, disconnecting")
	s.disconnect(session)
}

func (s *Server) clearStatus(session *ClientSession) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	session.Status = ""
}

func (s *Server) addPending(senderID string, targetID string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	pending := s.state.Pending[targetID]
	if pending == nil {
		pending = make(map[string]bool)
		s.state.Pending[targetID] = pending
	}
	pending[senderID] = true
}

func (s *Server) hasPending(senderID string, targetID string) bool {
	s.state.mu.RLock()
	defer s.state.mu.RUnlock()
	pending := s.state.Pending[targetID]
	if pending == nil {
		return false
	}
	return pending[senderID]
}

func (s *Server) removePending(senderID string, targetID string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	pending := s.state.Pending[targetID]
	if pending == nil {
		return
	}
	delete(pending, senderID)
	if len(pending) == 0 {
		delete(s.state.Pending, targetID)
	}
}

func (s *Server) clearPending(sessionID string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	delete(s.state.Pending, sessionID)
	for targetID, pending := range s.state.Pending {
		delete(pending, sessionID)
		if len(pending) == 0 {
			delete(s.state.Pending, targetID)
		}
	}
}
