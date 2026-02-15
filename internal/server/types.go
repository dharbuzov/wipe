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

// Server manages client connections and direct messaging state.
type Server struct {
	cfg   Config
	state *State
	log   *log.Logger
}

// State holds all in-memory server data.
type State struct {
	mu      sync.RWMutex
	Clients map[string]*ClientSession
	NextID  int64
	Pending map[string]map[string]bool
}

// ClientSession represents a connected client.
type ClientSession struct {
	ID        string
	Conn      net.Conn
	Nickname  string
	Outbound  chan string
	CloseOnce sync.Once
	Closed    int32
	Status    string
}
