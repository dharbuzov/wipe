package client

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"crypto/ed25519"
)

const tokenPrefix = "wipe1:"

type wipeTokenPayload struct {
	V       int    `json:"v"`
	FP      string `json:"fp"`
	Ed25519 string `json:"ed25519"`
	X25519  string `json:"x25519"`
}

func encodeWipeToken(peer Peer) (string, error) {
	payload := wipeTokenPayload{
		V:       1,
		FP:      peer.Fingerprint,
		Ed25519: base64.StdEncoding.EncodeToString(peer.Ed25519Public),
		X25519:  base64.StdEncoding.EncodeToString(peer.X25519Public[:]),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(raw)
	return tokenPrefix + enc, nil
}

func decodeWipeToken(token string) (Peer, error) {
	if !strings.HasPrefix(token, tokenPrefix) {
		return Peer{}, errors.New("invalid token prefix")
	}
	encoded := strings.TrimPrefix(token, tokenPrefix)
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return Peer{}, errors.New("invalid token encoding")
	}

	var payload wipeTokenPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return Peer{}, errors.New("invalid token payload")
	}
	if payload.V != 1 {
		return Peer{}, errors.New("unsupported token version")
	}
	if !strings.HasPrefix(payload.FP, "pk:") {
		return Peer{}, errors.New("invalid fingerprint")
	}

	edPub, err := base64.StdEncoding.DecodeString(payload.Ed25519)
	if err != nil {
		return Peer{}, errors.New("invalid ed25519 key encoding")
	}
	if len(edPub) != ed25519.PublicKeySize {
		return Peer{}, errors.New("invalid ed25519 key length")
	}

	xPub, err := base64.StdEncoding.DecodeString(payload.X25519)
	if err != nil {
		return Peer{}, errors.New("invalid x25519 key encoding")
	}
	if len(xPub) != 32 {
		return Peer{}, errors.New("invalid x25519 key length")
	}

	return newPeer(payload.FP, edPub, xPub)
}
