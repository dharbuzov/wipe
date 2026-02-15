package crypto

import (
	"bytes"
	"crypto/ed25519"
	"testing"
)

func TestRoundTripEncryptDecrypt(t *testing.T) {
	alice, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}
	bob, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}

	sharedA, err := DeriveSharedKey(alice, bob.X25519Public[:])
	if err != nil {
		t.Fatalf("shared key A: %v", err)
	}
	sharedB, err := DeriveSharedKey(bob, alice.X25519Public[:])
	if err != nil {
		t.Fatalf("shared key B: %v", err)
	}

	nonce := bytes.Repeat([]byte{0x01}, 12)
	payload, err := encryptDMWithNonceReader(sharedA, []byte("hello"), alice.Ed25519Private, bytes.NewReader(nonce))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	plain, err := DecryptDM(sharedB, payload, alice.Ed25519Public)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if string(plain) != "hello" {
		t.Fatalf("unexpected plaintext: %q", string(plain))
	}
}

func TestWrongKeyFailsDecryption(t *testing.T) {
	alice, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}
	bob, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}
	eve, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}

	sharedAB, err := DeriveSharedKey(alice, bob.X25519Public[:])
	if err != nil {
		t.Fatalf("shared key AB: %v", err)
	}
	sharedAE, err := DeriveSharedKey(alice, eve.X25519Public[:])
	if err != nil {
		t.Fatalf("shared key AE: %v", err)
	}

	nonce := bytes.Repeat([]byte{0x02}, 12)
	payload, err := encryptDMWithNonceReader(sharedAB, []byte("secret"), alice.Ed25519Private, bytes.NewReader(nonce))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	if _, err := DecryptDM(sharedAE, payload, alice.Ed25519Public); err == nil {
		t.Fatalf("expected decryption to fail with wrong key")
	}
}

func TestSignatureVerification(t *testing.T) {
	alice, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}
	bob, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}
	eve, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}

	shared, err := DeriveSharedKey(alice, bob.X25519Public[:])
	if err != nil {
		t.Fatalf("shared key: %v", err)
	}

	nonce := bytes.Repeat([]byte{0x03}, 12)
	payload, err := encryptDMWithNonceReader(shared, []byte("hello"), alice.Ed25519Private, bytes.NewReader(nonce))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	if _, err := DecryptDM(shared, payload, alice.Ed25519Public); err != nil {
		t.Fatalf("verify should pass: %v", err)
	}

	if _, err := DecryptDM(shared, payload, eve.Ed25519Public); err == nil {
		t.Fatalf("expected verify to fail with wrong sender key")
	}
}

func TestPayloadLayoutValidation(t *testing.T) {
	alice, err := NewIdentity()
	if err != nil {
		t.Fatalf("new identity: %v", err)
	}
	var shared [32]byte

	tooShort := bytes.Repeat([]byte{0x00}, 12+16+ed25519.SignatureSize-1)
	if _, err := DecryptDM(shared, tooShort, alice.Ed25519Public); err == nil {
		t.Fatalf("expected error for short payload")
	}

	badSig := bytes.Repeat([]byte{0x00}, 12+16+ed25519.SignatureSize)
	if _, err := DecryptDM(shared, badSig, alice.Ed25519Public); err == nil {
		t.Fatalf("expected error for invalid signature/decryption")
	}
}
