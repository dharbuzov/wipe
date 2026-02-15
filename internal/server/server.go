package server

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/dharbuzov/wipe/internal/commands"
	"github.com/dharbuzov/wipe/internal/logging"
	wire "github.com/dharbuzov/wipe/internal/protocol"
)

// New creates a server with initial state.
func New(cfg Config) *Server {
	st := &State{
		Clients: make(map[string]*ClientSession),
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
		s.logInbound(session, line)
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
	case commands.CommandMsg:
		if len(cmd.Args) == 0 || strings.TrimSpace(cmd.Args[0]) == "" {
			return errors.New("usage: /msg <text>")
		}
		s.log.Printf("intent=msg id=%s", session.ID)
		if handled := s.handleDirectMessage(session, cmd.Args[0]); handled {
			return nil
		}
		return errors.New("direct messages only; use @pk:<fingerprint> <text>")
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
	if !strings.HasPrefix(targetToken, "@pk:") {
		s.sendLine(session, "direct target must be @pk:<fingerprint>")
		return true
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

	s.sendLineMeta(session, "[dm -> "+targetNick+"] "+body, relayLogMeta{
		Type: "MSG",
		From: session.Nickname,
		To:   targetNick,
		Data: body,
	})
	if target.ID != session.ID {
		s.sendLineMeta(target, "[dm <- "+session.Nickname+"] "+body, relayLogMeta{
			Type: "MSG",
			From: session.Nickname,
			To:   targetNick,
			Data: body,
		})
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
	s.sendLineMeta(session, line, extractLogMetaFromLine(line, session))
}

func (s *Server) sendLineMeta(session *ClientSession, line string, meta relayLogMeta) {
	if atomic.LoadInt32(&session.Closed) == 1 {
		s.logOutboundMeta(meta, "dropped", "closed")
		return
	}
	if logging.DevMode() {
		s.log.Printf("proto=tx line=%q", line)
	}
	s.logOutboundMeta(meta, "delivered", "")
	select {
	case session.Outbound <- line:
	default:
		s.logOutboundMeta(meta, "dropped", "backpressure")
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
		close(session.Outbound)
		_ = session.Conn.Close()
	})
}

func helpText() string {
	return strings.Join([]string{
		"Commands:",
		"/help - show this help",
		"/msg @pk:<fingerprint> <text> - send direct message",
		"/nick <name> - change nickname",
		"/status <value> - set presence status",
		"/direct <nickname> - request a direct conversation",
		"/accept <nickname> - accept a direct request",
		"/ignore <nickname> - ignore a direct request",
		"/id - show your identity and WIPE token",
		"/trust <wipe-token> <alias> - trust a peer",
		"/trusted - list trusted peers",
		"/whois <alias> - show trusted peer details",
		"/panic - wipe state and disconnect",
		"/quit - disconnect",
	}, "\n")
}

func (s *Server) handlePanic(session *ClientSession) {
	s.log.Printf("intent=panic id=%s", session.ID)
	s.clearStatus(session)
	s.clearPending(session.ID)
	s.sendLineMeta(session, "[PANIC] state wiped, disconnecting", relayLogMeta{
		Type: "SYS",
		From: "system",
		To:   session.Nickname,
		Data: "panic",
	})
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

func (s *Server) logInbound(session *ClientSession, line string) {
	msg := extractLogMetaFromLine(line, session)
	s.log.Printf("[RELAY][IN] type=%s from=%s to=%s data=%s remote=%s",
		msg.Type, msg.From, msg.To, msg.Data, session.Conn.RemoteAddr().String())
}

func (s *Server) logOutboundMeta(msg relayLogMeta, status string, reason string) {
	suffix := ""
	if reason != "" {
		suffix = " reason=" + reason
	}
	s.log.Printf("[RELAY][OUT] type=%s from=%s to=%s status=%s%s",
		msg.Type, msg.From, msg.To, status, suffix)
}

type relayWireLog struct {
	Type string
	From string
	To   string
	Data string
}

func extractWireMessage(line string) relayWireLog {
	idx := strings.Index(line, wire.Version+"|")
	if idx < 0 {
		return relayWireLog{Type: "RAW", From: "-", To: "-", Data: line}
	}
	wireLine := line[idx:]
	msg, err := wire.ParseLine(wireLine)
	if err != nil {
		return relayWireLog{Type: "RAW", From: "-", To: "-", Data: line}
	}
	return relayWireLog{Type: string(msg.Type), From: msg.From, To: msg.To, Data: msg.Data}
}

type relayLogMeta struct {
	Type string
	From string
	To   string
	Data string
}

func extractLogMetaFromLine(line string, session *ClientSession) relayLogMeta {
	if strings.Contains(line, wire.Version+"|") {
		msg := extractWireMessage(line)
		return relayLogMeta{Type: msg.Type, From: msg.From, To: msg.To, Data: msg.Data}
	}

	cmd, err := commands.ParseLine(line)
	if err != nil {
		return relayLogMeta{Type: "RAW", From: "-", To: "-", Data: line}
	}

	if cmd.Type == commands.CommandMsg {
		body := ""
		if len(cmd.Args) > 0 {
			body = strings.TrimSpace(cmd.Args[0])
		}
		if strings.HasPrefix(body, "@") {
			fields := strings.Fields(body)
			target := strings.TrimPrefix(fields[0], "@")
			text := strings.TrimSpace(strings.TrimPrefix(body, fields[0]))
			return relayLogMeta{Type: "MSG", From: session.Nickname, To: target, Data: text}
		}
		return relayLogMeta{Type: "MSG", From: session.Nickname, To: "-", Data: body}
	}

	return relayLogMeta{Type: "CMD", From: session.Nickname, To: "-", Data: line}
}
