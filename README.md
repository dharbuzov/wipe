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
/nick neon-fox
/join lobby
hello everyone
@sam are you here?
/status coding
/direct sam
/accept sam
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
- Optional Ed25519 signatures

See details: docs/ARCHITECTURE.md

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

### Direct Message

```mermaid
sequenceDiagram
    participant A as Client A
    participant R as Relay
    participant B as Client B
    A->>R: W0|MSG|pk:A|@pk:B|BASE64("hello")
    R->>B: W0|MSG|pk:A|@pk:B|BASE64("hello")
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
