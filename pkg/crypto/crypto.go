package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/hkdf"
)

const (
	hkdfInfo = "WIPE-DM-v1"
)

// Identity holds long-term Ed25519 keys and a separate X25519 keypair.
type Identity struct {
	Ed25519Public  ed25519.PublicKey
	Ed25519Private ed25519.PrivateKey
	X25519Public   [32]byte
	X25519Private  [32]byte
}

// NewIdentity generates a new Ed25519 identity keypair and a separate X25519 keypair.
func NewIdentity() (Identity, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Identity{}, err
	}

	var xPriv [32]byte
	if _, err := io.ReadFull(rand.Reader, xPriv[:]); err != nil {
		return Identity{}, err
	}
	xPub, err := curve25519.X25519(xPriv[:], curve25519.Basepoint)
	if err != nil {
		return Identity{}, err
	}
	var xPubArr [32]byte
	copy(xPubArr[:], xPub)

	return Identity{
		Ed25519Public:  pub,
		Ed25519Private: priv,
		X25519Public:   xPubArr,
		X25519Private:  xPriv,
	}, nil
}

// Fingerprint returns the pk:<fingerprint> string for the Ed25519 public key.
func (id Identity) Fingerprint() string {
	sum := sha256.Sum256(id.Ed25519Public)
	return "pk:" + hex.EncodeToString(sum[:16])
}

// DeriveSharedKey computes the shared secret via X25519 and derives a 32-byte key via HKDF-SHA256.
func DeriveSharedKey(my Identity, peerX25519Pub []byte) ([32]byte, error) {
	if len(peerX25519Pub) != 32 {
		return [32]byte{}, errors.New("peer X25519 public key must be 32 bytes")
	}

	shared, err := curve25519.X25519(my.X25519Private[:], peerX25519Pub)
	if err != nil {
		return [32]byte{}, err
	}

	rd := hkdf.New(sha256.New, shared, nil, []byte(hkdfInfo))
	var key [32]byte
	if _, err := io.ReadFull(rd, key[:]); err != nil {
		return [32]byte{}, err
	}
	return key, nil
}

// EncryptDM encrypts plaintext and appends a mandatory Ed25519 signature.
func EncryptDM(sharedKey [32]byte, plaintext []byte, signer ed25519.PrivateKey) ([]byte, error) {
	return encryptDMWithNonceReader(sharedKey, plaintext, signer, rand.Reader)
}

// DecryptDM verifies the Ed25519 signature and decrypts the payload.
func DecryptDM(sharedKey [32]byte, payload []byte, sender ed25519.PublicKey) ([]byte, error) {
	if len(sender) != ed25519.PublicKeySize {
		return nil, errors.New("invalid sender Ed25519 public key")
	}

	nonce, ciphertextTag, signature, err := splitPayload(payload)
	if err != nil {
		return nil, err
	}

	toVerify := make([]byte, 0, len(nonce)+len(ciphertextTag))
	toVerify = append(toVerify, nonce...)
	toVerify = append(toVerify, ciphertextTag...)
	if !ed25519.Verify(sender, toVerify, signature) {
		return nil, errors.New("signature verification failed")
	}

	aead, err := chacha20poly1305.New(sharedKey[:])
	if err != nil {
		return nil, err
	}

	plaintext, err := aead.Open(nil, nonce, ciphertextTag, nil)
	if err != nil {
		return nil, errors.New("decryption failed")
	}
	return plaintext, nil
}

func encryptDMWithNonceReader(sharedKey [32]byte, plaintext []byte, signer ed25519.PrivateKey, nonceRand io.Reader) ([]byte, error) {
	if len(signer) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid Ed25519 private key")
	}

	aead, err := chacha20poly1305.New(sharedKey[:])
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, chacha20poly1305.NonceSize)
	if _, err := io.ReadFull(nonceRand, nonce); err != nil {
		return nil, err
	}

	ciphertextTag := aead.Seal(nil, nonce, plaintext, nil)
	toSign := make([]byte, 0, len(nonce)+len(ciphertextTag))
	toSign = append(toSign, nonce...)
	toSign = append(toSign, ciphertextTag...)
	signature := ed25519.Sign(signer, toSign)

	payload := make([]byte, 0, len(toSign)+len(signature))
	payload = append(payload, toSign...)
	payload = append(payload, signature...)
	return payload, nil
}

func splitPayload(payload []byte) ([]byte, []byte, []byte, error) {
	minLen := chacha20poly1305.NonceSize + chacha20poly1305.Overhead + ed25519.SignatureSize
	if len(payload) < minLen {
		return nil, nil, nil, fmt.Errorf("payload too short: %d", len(payload))
	}

	nonce := payload[:chacha20poly1305.NonceSize]
	signature := payload[len(payload)-ed25519.SignatureSize:]
	ciphertextTag := payload[chacha20poly1305.NonceSize : len(payload)-ed25519.SignatureSize]
	if len(ciphertextTag) < chacha20poly1305.Overhead {
		return nil, nil, nil, errors.New("ciphertext too short")
	}
	return nonce, ciphertextTag, signature, nil
}
