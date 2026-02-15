package client

import "testing"

func TestNormalizeAddressDefaultPort(t *testing.T) {
	addr, err := normalizeAddress("localhost")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if addr != "localhost:"+DEFAULT_PORT {
		t.Fatalf("unexpected addr: %s", addr)
	}
}

func TestNormalizeAddressWithScheme(t *testing.T) {
	addr, err := normalizeAddress("wipe://relay.example.com")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if addr != "relay.example.com:"+DEFAULT_PORT {
		t.Fatalf("unexpected addr: %s", addr)
	}
}

func TestNormalizeAddressExplicitPort(t *testing.T) {
	addr, err := normalizeAddress("127.0.0.1:9000")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if addr != "127.0.0.1:9000" {
		t.Fatalf("unexpected addr: %s", addr)
	}
}

func TestNormalizeAddressInvalidPort(t *testing.T) {
	if _, err := normalizeAddress("localhost:99999"); err == nil {
		t.Fatalf("expected error for invalid port")
	}
}

func TestParseConnectArg(t *testing.T) {
	addr, err := parseConnectArg("/connect localhost")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if addr != "localhost:"+DEFAULT_PORT {
		t.Fatalf("unexpected addr: %s", addr)
	}
}
