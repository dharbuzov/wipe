# Architecture and Design

WIPE has two roles:

- Relay (server)
- Client (terminal)

## Design focus

- Minimal relay
- Terminal client
- Line-based protocol
- No persistence

## Relay responsibilities

- Accept TCP connections
- Forward messages only
- Maintain in-memory state for active connections
- No persistence

## Client responsibilities

- Connect to a relay
- Manage nickname, rooms, status
- Handle direct requests and DMs
- Perform cryptography (future target)

## State (current implementation)

- Connected clients (in memory)
- Rooms and membership (in memory)
- Pending direct requests (in memory)
- Status per client (in memory)

## Invariants

- No message history
- No offline delivery
- Relay does not store payloads
- Single connection per client session
- All state is wiped on disconnect

## Crypto (WIPE)

WIPE uses client-side cryptography. The relay never sees plaintext.

Status:
- This repository contains a minimal learning implementation.
- Cryptography is a documented target behavior, not fully implemented here.

### Primitives

- Identity: Ed25519
- Key agreement: X25519
- Encryption: ChaCha20-Poly1305
- Optional signatures: Ed25519

### Key Agreement

For a direct peer:

shared_secret = X25519(sk_A, pk_B)

- Stored in memory only
- Recomputed as needed
- Never persisted

### Encryption

Algorithm: ChaCha20-Poly1305

For each message:
- Generate random 96-bit nonce
- Encrypt plaintext
- Produce authenticated ciphertext

Payload format:

nonce || ciphertext || auth_tag

All encoded as Base64 in the WIPE-MINI DATA field.

### Optional Signatures

If used, Ed25519 signatures are appended to the payload:

DATA = BASE64(nonce || ciphertext || tag || signature)

### Non-Goals

- No key recovery
- No multi-device sync
- No server-side key storage

## Threat Model

### Protects Against

- Relay reading message content
- Message persistence by the relay
- Replay from relay storage

### Does NOT Protect Against

- Compromised client devices
- Traffic analysis or metadata leakage
- Offline delivery loss

### Tradeoffs

- Ephemeral delivery only
- No history or sync
- Privacy through simplicity
