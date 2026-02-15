package server

import (
	"net"
	"testing"
)

func TestPendingRequestsLifecycle(t *testing.T) {
	s := New(Config{Addr: ":0"})
	if s.hasPending("a", "b") {
		t.Fatalf("expected no pending")
	}

	s.addPending("a", "b")
	if !s.hasPending("a", "b") {
		t.Fatalf("expected pending after add")
	}

	s.removePending("a", "b")
	if s.hasPending("a", "b") {
		t.Fatalf("expected pending removed")
	}

	s.addPending("a", "b")
	s.addPending("c", "b")
	s.clearPending("a")
	if s.hasPending("a", "b") {
		t.Fatalf("expected pending cleared for a")
	}
	if !s.hasPending("c", "b") {
		t.Fatalf("expected c->b to remain")
	}

	s.clearPending("b")
	if s.hasPending("c", "b") {
		t.Fatalf("expected pending cleared for b")
	}
}

func TestPanicClearsState(t *testing.T) {
	s := New(Config{Addr: ":0"})
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	session := s.newSession(c1)
	s.addClient(session)
	session.Status = "coding"
	s.joinRoom(session, "lobby")

	other := s.newSession(c2)
	s.addClient(other)
	s.addPending(other.ID, session.ID)

	s.handlePanic(session)

	if session.Status != "" {
		t.Fatalf("expected status cleared")
	}
	if s.hasPending(other.ID, session.ID) {
		t.Fatalf("expected pending cleared")
	}
	if session.CurrentRoom != "" {
		t.Fatalf("expected room cleared")
	}
	if _, ok := s.state.Rooms["lobby"]; ok {
		t.Fatalf("expected room removed when empty")
	}
}
