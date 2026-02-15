package server

import (
	"log"
	"net"
	"sync"
)

// Config configures the TCP server.
type Config struct {
	Addr           string
	OutboundBuffer int
	Logger         *log.Logger
}

// Server manages client connections and room state.
type Server struct {
	cfg   Config
	state *State
	log   *log.Logger
}

// State holds all in-memory server data.
type State struct {
	mu      sync.RWMutex
	Clients map[string]*ClientSession
	Rooms   map[string]*Room
	NextID  int64
	Pending map[string]map[string]bool
}

// ClientSession represents a connected client.
type ClientSession struct {
	ID          string
	Conn        net.Conn
	Nickname    string
	CurrentRoom string
	Outbound    chan string
	CloseOnce   sync.Once
	Closed      int32
	Status      string
}

// Room groups clients by name.
type Room struct {
	Name    string
	Members map[string]*ClientSession
}

// Broadcaster sends messages to all clients in a room.
type Broadcaster interface {
	Broadcast(room string, line string) error
}
