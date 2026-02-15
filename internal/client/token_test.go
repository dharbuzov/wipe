package client

import (
	"encoding/base64"
	"testing"
)

func TestTokenEncodeDecode(t *testing.T) {
	peer, err := newPeer("pk:abcd", make([]byte, 32), make([]byte, 32))
	if err != nil {
		t.Fatalf("new peer: %v", err)
	}
	token, err := encodeWipeToken(peer)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := decodeWipeToken(token)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Fingerprint != peer.Fingerprint {
		t.Fatalf("fingerprint mismatch")
	}
}

func TestTokenValidation(t *testing.T) {
	_, err := decodeWipeToken("nope")
	if err == nil {
		t.Fatalf("expected invalid prefix")
	}

	bad := tokenPrefix + base64.RawURLEncoding.EncodeToString([]byte(`{"v":2}`))
	if _, err := decodeWipeToken(bad); err == nil {
		t.Fatalf("expected version error")
	}
}
