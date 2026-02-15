package client

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Peer struct {
	Fingerprint   string
	Alias         string
	Ed25519Public ed25519.PublicKey
	X25519Public  [32]byte
}

type peerRecord struct {
	Fingerprint   string `json:"fingerprint"`
	Alias         string `json:"alias"`
	Ed25519Public string `json:"ed25519_public"`
	X25519Public  string `json:"x25519_public"`
}

func loadPeers(profile string) (map[string]Peer, error) {
	path, err := peersPath(profile)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]Peer{}, nil
		}
		return nil, err
	}

	var stored map[string]peerRecord
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, err
	}

	out := make(map[string]Peer, len(stored))
	for key, rec := range stored {
		peer, err := decodePeerRecord(rec)
		if err != nil {
			return nil, err
		}
		out[key] = peer
	}
	return out, nil
}

func savePeers(profile string, peers map[string]Peer) error {
	if err := ensureConfigDir(profile); err != nil {
		return err
	}
	path, err := peersPath(profile)
	if err != nil {
		return err
	}

	stored := make(map[string]peerRecord, len(peers))
	for fp, peer := range peers {
		stored[fp] = peerRecord{
			Fingerprint:   peer.Fingerprint,
			Alias:         peer.Alias,
			Ed25519Public: base64.StdEncoding.EncodeToString(peer.Ed25519Public),
			X25519Public:  base64.StdEncoding.EncodeToString(peer.X25519Public[:]),
		}
	}

	data, _ := json.MarshalIndent(stored, "", "  ")
	return os.WriteFile(path, data, 0600)
}

func newPeer(fingerprint string, edPubRaw, xPubRaw []byte) (Peer, error) {
	if fingerprint == "" {
		return Peer{}, errors.New("fingerprint required")
	}
	if len(edPubRaw) != ed25519.PublicKeySize {
		return Peer{}, errors.New("invalid ed25519 public key length")
	}
	if len(xPubRaw) != 32 {
		return Peer{}, errors.New("invalid x25519 public key length")
	}

	var xPubArr [32]byte
	copy(xPubArr[:], xPubRaw)
	return Peer{
		Fingerprint:   fingerprint,
		Alias:         "",
		Ed25519Public: edPubRaw,
		X25519Public:  xPubArr,
	}, nil
}

func decodePeerRecord(rec peerRecord) (Peer, error) {
	edPub, err := base64.StdEncoding.DecodeString(rec.Ed25519Public)
	if err != nil {
		return Peer{}, errors.New("invalid ed25519 public key encoding")
	}
	xPub, err := base64.StdEncoding.DecodeString(rec.X25519Public)
	if err != nil {
		return Peer{}, errors.New("invalid x25519 public key encoding")
	}
	peer, err := newPeer(rec.Fingerprint, edPub, xPub)
	if err != nil {
		return Peer{}, err
	}
	peer.Alias = rec.Alias
	return peer, nil
}

func peersPath(profile string) (string, error) {
	dir, err := profileDir(profile)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "trusted.json"), nil
}

func aliasIndex(peers map[string]Peer) map[string]string {
	out := make(map[string]string, len(peers))
	for fp, peer := range peers {
		if peer.Alias == "" {
			continue
		}
		out[strings.ToLower(peer.Alias)] = fp
	}
	return out
}
