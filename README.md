# WIPE

WIPE is a privacy-first, ephemeral, relay-based messenger.

Core idea: deliver now, wipe immediately.

## Principles

- Ephemeral by design (no history, no persistence)
- Dumb relays (forward only)
- Clients handle crypto
- Terminal-first UX

## Quickstart

Start the relay (default port 7331):

```
go run cmd/server/main.go
```

Start the client:

```
go run cmd/client/main.go
```

Connect to a relay:

```
/connect localhost
```

Example session:

```
/id
/trust <wipe-token> alice
/msg @alice hello
/panic
```

Default port:
- If no port is provided, the client appends :7331

## Protocol Summary

WIPE-MINI uses one-line messages:

W0|TYPE|FROM|TO|DATA

See full spec: docs/PROTOCOL.md

## Crypto Summary

- X25519 for key agreement
- ChaCha20-Poly1305 for encryption
- Ed25519 signatures (required)

See details: docs/CRYPTO.md

## Crypto (Short)

WIPE uses client-side cryptography. Relays never decrypt or verify; they only route. Identities are Ed25519 keys shared out-of-band, direct messages use X25519 + HKDF-SHA256 to derive a ChaCha20-Poly1305 key, and DATA carries the encrypted payload as Base64.

## How To Send E2E Messages

1) Start relay and two clients (two terminals).
2) On each client, run:
```
/id
```
3) Copy the `wipe_token` from client A and trust it on client B:
```
/trust <wipe-token> alice
```
4) Do the same in reverse (client B token -> client A trust).
5) Send an encrypted DM using alias or fingerprint:
```
/msg @alice hello
```
or
```
/msg @pk:<fingerprint> hello
```

Notes:
- Only direct messages exist (no rooms).
- Unencrypted messages are rejected by the client.
- Aliases are local only; the wire always uses `@pk:<fingerprint>`.

## Diagrams

### Connect + HELLO

```mermaid
sequenceDiagram
    participant C as Client
    participant R as Relay
    C->>R: TCP connect
    C->>R: W0|HELLO|pk:A|*|BASE64("nick=neon-fox")
    R-->>C: W0|SYS|server|@pk:A|BASE64("ok")
```

### Direct Message (Encrypted)

```mermaid
sequenceDiagram
    participant A as Client A
    participant R as Relay
    participant B as Client B
    Note over A,B: OOB share Ed25519 + X25519 public keys
    A->>A: shared_secret = X25519(skA, pkB)
    A->>A: key = HKDF-SHA256(shared_secret, "WIPE-DM-v1")
    A->>R: W0|MSG|pk:A|@pk:B|BASE64(nonce||ciphertext||tag||sig)
    R->>B: W0|MSG|pk:A|@pk:B|BASE64(nonce||ciphertext||tag||sig)
    B->>B: verify sig, decrypt
```

### Panic (optional)

```mermaid
sequenceDiagram
    participant C as Client
    participant R as Relay
    C->>C: /panic (wipe state)
    C-->>R: TCP disconnect
    R-->>R: drop in-memory state
```

## Documentation

- docs/PROTOCOL.md
- docs/COMMANDS.md
- docs/ARCHITECTURE.md
- docs/CRYPTO.md
