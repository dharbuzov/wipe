# WIPE Crypto Specification (v1)

This document defines how WIPE clients encrypt and authenticate payloads. Relays are dumb pipes: they never decrypt or verify; they only route.

## Primitives

- Identity keys: Ed25519 (sign/verify)
- Key agreement: X25519 (ECDH)
- Key derivation: HKDF-SHA256
- Encryption: ChaCha20-Poly1305 (AEAD, 32-byte key, 12-byte nonce, 16-byte tag)
- Encoding: Base64 in the wire DATA field

## Identity Model

- Each client generates a long-term Ed25519 identity keypair locally.
- Public identity is shared out-of-band (QR, email, Signal, etc.).
- Identity string format in the protocol: `pk:<fingerprint>`
  - `fingerprint` is the lowercase hex of `SHA-256(ed25519_public_key)` truncated to 16 bytes (32 hex chars).
- Nicknames are cosmetic and not part of trust.

## Key Agreement and Derivation (DM)

For direct messages between A and B:

- Each client generates a separate X25519 keypair.
- The public X25519 key is exchanged out-of-band alongside the Ed25519 identity key.

Shared secret:

```
shared_secret = X25519(skA_x25519, pkB_x25519)
```

AEAD key derivation:

```
key = HKDF-SHA256(ikm=shared_secret, salt="", info="WIPE-DM-v1", length=32)
```

## Encrypted Payload Format

Wire format remains:

```
W0|TYPE|FROM|TO|DATA
```

For encrypted payloads, DATA is:

```
BASE64( nonce || ciphertext || auth_tag [|| signature] )
```

Where:

- `nonce`: 12 bytes, cryptographically random, unique per message.
- `ciphertext || auth_tag`: output of ChaCha20-Poly1305.
- `signature` (required):
  - Ed25519 signature over `(nonce || ciphertext || auth_tag)`.
  - Appended as raw bytes before Base64 encoding.
  - Receiver verifies signature against sender identity key.

## Decryption and Verification (Receiver)

1. Lookup sender Ed25519 public key using the `FROM` field.
2. Recompute shared secret using X25519.
3. Derive AEAD key via HKDF-SHA256.
4. Verify signature; if verification fails, discard the message.
5. Decrypt with ChaCha20-Poly1305; if decryption fails, discard silently.

## Replay and Ordering

- WIPE does not guarantee replay protection or ordering.
- No history and no persistence means replay protection is optional.
- Future versions may add counters or ratchets.

## Panic Semantics (Crypto)

On `/panic`, the client:

- Wipes all private keys and derived shared secrets from memory.
- Closes the connection immediately.
- Does not attempt to notify peers.

This reduces exposure of sensitive material in memory.

## Threat Model (Crypto)

Protects against:

- Relay reading message content.
- Passive network observers.

Does NOT protect against:

- Compromised endpoints.
- Traffic analysis.
- Malicious peers who already have your public key.

Relay-visible metadata:

- `FROM`, `TO`, message type, timing, and size (DATA length).

## Manual Test (No Automated Client Tests)

1. Start relay: `go run cmd/server/main.go`
2. Run two clients: `go run cmd/client/main.go` (in two terminals)
3. On each client, run `/id` and copy the `wipe_token`.
4. On each client, trust the other side using `/trust <wipe-token> <alias>`.
5. Send DM using `/msg @alias hello` (or `/msg @pk:<fingerprint> hello`).
