# WIPE

WIPE is a privacy-first, **direct-message only** messenger with a dumb relay and strong client-side crypto.

Core idea: **deliver now, wipe immediately**.

## Why WIPE

- **No history**: nothing is stored, nothing to leak later
- **Dumb relay**: forwards only, never decrypts
- **Client-side crypto**: Ed25519 + X25519 + ChaCha20-Poly1305
- **Terminal-first**: simple CLI workflow

## Relay Concept

The relay is a **dumb pipe**:

- Accepts TCP connections
- Forwards messages only
- Never decrypts, never verifies
- Keeps only in-memory connection state
- Drops messages if the recipient is offline
- Anyone can deploy a relay on their own server with a static IP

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
/connect <host[:port]>
```

## Trust + Message Flow (E2E)

1) On each client, print your identity and token:
```
/id
```

2) Exchange tokens out-of-band and trust each other:
```
/trust <wipe-token> alice
```

3) Send an encrypted DM:
```
/msg @alice hello
```

Notes:
- **Only direct messages exist** (no rooms).
- **Unencrypted messages are rejected** by the client.
- Aliases are local-only; the wire always uses `@pk:<fingerprint>`.

## Protocol + Crypto (Short)

Wire format:

```
W0|TYPE|FROM|TO|DATA
```

Crypto summary:
- X25519 for key agreement
- HKDF-SHA256 for key derivation
- ChaCha20-Poly1305 for encryption
- Ed25519 signatures **required**

See:
- `docs/PROTOCOL.md`
- `docs/CRYPTO.md`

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

### Token Trust (Client UX)

```mermaid
sequenceDiagram
    participant A as Client A
    participant B as Client B
    A->>A: /id → wipe_token
    A-->>B: share wipe_token (OOB)
    B->>B: /trust <wipe-token> alice
    B->>B: alias "alice" → pk:...
```

### Direct Message (Encrypted)

```mermaid
sequenceDiagram
    participant A as Client A
    participant R as Relay
    participant B as Client B
    Note over A,B: OOB share WIPE tokens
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

- `docs/PROTOCOL.md`
- `docs/COMMANDS.md`
- `docs/ARCHITECTURE.md`
- `docs/CRYPTO.md`
