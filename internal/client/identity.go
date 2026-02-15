package client

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	wipecrypto "github.com/dharbuzov/wipe/pkg/crypto"
)

type storedIdentity struct {
	Ed25519Public  string `json:"ed25519_public"`
	Ed25519Private string `json:"ed25519_private"`
	X25519Public   string `json:"x25519_public"`
	X25519Private  string `json:"x25519_private"`
}

func loadOrCreateIdentity(profile string) (wipecrypto.Identity, bool, error) {
	path, err := identityPath(profile)
	if err != nil {
		return wipecrypto.Identity{}, false, err
	}

	if data, err := os.ReadFile(path); err == nil {
		id, err := decodeIdentity(data)
		return id, false, err
	}

	id, err := wipecrypto.NewIdentity()
	if err != nil {
		return wipecrypto.Identity{}, false, err
	}

	if err := ensureConfigDir(profile); err != nil {
		return wipecrypto.Identity{}, false, err
	}
	if err := os.WriteFile(path, encodeIdentity(id), 0600); err != nil {
		return wipecrypto.Identity{}, false, err
	}
	return id, true, nil
}

func decodeIdentity(data []byte) (wipecrypto.Identity, error) {
	var stored storedIdentity
	if err := json.Unmarshal(data, &stored); err != nil {
		return wipecrypto.Identity{}, err
	}

	edPub, err := base64.StdEncoding.DecodeString(stored.Ed25519Public)
	if err != nil {
		return wipecrypto.Identity{}, errors.New("invalid ed25519 public key encoding")
	}
	edPriv, err := base64.StdEncoding.DecodeString(stored.Ed25519Private)
	if err != nil {
		return wipecrypto.Identity{}, errors.New("invalid ed25519 private key encoding")
	}
	xPub, err := base64.StdEncoding.DecodeString(stored.X25519Public)
	if err != nil {
		return wipecrypto.Identity{}, errors.New("invalid x25519 public key encoding")
	}
	xPriv, err := base64.StdEncoding.DecodeString(stored.X25519Private)
	if err != nil {
		return wipecrypto.Identity{}, errors.New("invalid x25519 private key encoding")
	}

	id, err := newIdentityFromBytes(edPub, edPriv, xPub, xPriv)
	if err != nil {
		return wipecrypto.Identity{}, err
	}
	return id, nil
}

func encodeIdentity(id wipecrypto.Identity) []byte {
	stored := storedIdentity{
		Ed25519Public:  base64.StdEncoding.EncodeToString(id.Ed25519Public),
		Ed25519Private: base64.StdEncoding.EncodeToString(id.Ed25519Private),
		X25519Public:   base64.StdEncoding.EncodeToString(id.X25519Public[:]),
		X25519Private:  base64.StdEncoding.EncodeToString(id.X25519Private[:]),
	}
	data, _ := json.MarshalIndent(stored, "", "  ")
	return data
}

func newIdentityFromBytes(edPub, edPriv, xPub, xPriv []byte) (wipecrypto.Identity, error) {
	if len(xPub) != 32 || len(xPriv) != 32 {
		return wipecrypto.Identity{}, errors.New("invalid x25519 key length")
	}
	var xPubArr [32]byte
	copy(xPubArr[:], xPub)
	var xPrivArr [32]byte
	copy(xPrivArr[:], xPriv)

	return wipecrypto.Identity{
		Ed25519Public:  edPub,
		Ed25519Private: edPriv,
		X25519Public:   xPubArr,
		X25519Private:  xPrivArr,
	}, nil
}

func identityPath(profile string) (string, error) {
	dir, err := profileDir(profile)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "identity.json"), nil
}

func ensureConfigDir(profile string) error {
	dir, err := profileDir(profile)
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0700)
}

func profileDir(profile string) (string, error) {
	if profile == "" {
		return "", errors.New("profile required")
	}
	dir, err := os.UserConfigDir()
	if err == nil && dir != "" {
		return filepath.Join(dir, "wipe", "profiles", profile), nil
	}
	return filepath.Join(".", ".wipe", "profiles", profile), nil
}

// Manual test:
// 1) Run two clients with different profiles: `--profile alice` and `--profile bob`.
// 2) Verify /id shows different fingerprints.
// 3) Use /trust on each side and send `@pk:<fingerprint> hello`.
