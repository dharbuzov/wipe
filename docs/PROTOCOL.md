# WIPE-MINI Protocol (v0)

## Overview

WIPE-MINI is a minimal, privacy-first chat protocol designed for ephemeral, relay-based communication.

Core idea:

> Deliver -> Wipe

- No message history
- No accounts
- No offline delivery
- Relays are dumb pipes
- Clients handle cryptography
- Everything happens now

This protocol is intentionally small and readable. It is designed to be implemented in a few hundred lines of code.

---

## Design Principles

1. Ephemeral by design
   - If a recipient is offline, the message is dropped.
   - No storage, no replay, no sync.

2. Relay is not trusted
   - Relay only forwards messages.
   - Relay does not decrypt payloads.
   - Relay does not persist data.

3. Client-side cryptography
   - End-to-end encryption is handled by clients.
   - Relay never sees plaintext.

4. Minimal surface
   - Few message types
   - Line-based protocol
   - No JSON, no XML

---

## Message Framing

Each message is exactly one UTF-8 line:

W0|TYPE|FROM|TO|DATA

### Fields

| Field | Description |
|---|---|
| W0 | Protocol version (WIPE v0) |
| TYPE | Message type |
| FROM | Sender identity |
| TO | Recipient (* or @id) |
| DATA | Base64-encoded payload |

Delimiter: |
Encoding: UTF-8
Payload encoding: Base64

---

## Message Types (Must-Have)

Only five message types exist:

| Type | Purpose |
|---|---|
| HELLO | Identity announcement |
| MSG | Direct message (DM) |
| SYS | System events |
| ERR | Errors |
| PING | Keepalive |

No other message types are required.

---

## Identity Model

- Identity is cryptographic, not an account.
- Each client generates keys locally.

### Cryptographic Primitives

| Purpose | Algorithm |
|---|---|
| Identity | Ed25519 |
| Key agreement | X25519 |
| Encryption | ChaCha20-Poly1305 |

### Identity Format

pk:<fingerprint>

Example:

pk:ab12cd34

Nicknames are local aliases only and are not part of the protocol.

---

## HELLO (Handshake)

Sent immediately after connecting to a relay:

W0|HELLO|pk:ab12cd|*|BASE64("nick=neon-fox")

Relay behavior:
- Maps pk -> connection
- Does not authenticate
- Does not persist anything

---

## MSG (Chat Message)

### Plaintext (v0)

W0|MSG|pk:A|@pk:B|BASE64("hello")

Note: The current WIPE client disables plaintext messages and only accepts encrypted payloads.

### Encrypted (v1)

W0|MSG|pk:A|@pk:B|BASE64(nonce || ciphertext || auth_tag || signature)

Relay behavior:
- If recipient is online -> forward
- If offline -> drop
- No buffering

---

## Encrypted Payloads (WIPE v1)

When encryption is enabled, DATA is interpreted as:

```
BASE64( nonce || ciphertext || auth_tag || signature )
```

See `docs/CRYPTO.md` for the full cryptographic specification, key agreement, and signature rules.

---

## Trust Tokens (Client UX)

Clients exchange a single WIPE token out-of-band to establish trust. The relay is not involved.

Token format:

```
wipe1:<base64url(json)>
```

Payload fields:

```
{
  "v": 1,
  "fp": "pk:<fingerprint>",
  "ed25519": "<base64(ed25519_public_bytes)>",
  "x25519": "<base64(x25519_public_bytes)>"
}
```

Tokens contain only public data and are safe to share over insecure channels.

---

## SYS (System Messages)

System messages are informational only.

Examples:

W0|SYS|server|*|BASE64("user joined")
W0|SYS|server|@pk:A|BASE64("direct accepted")

Clients interpret SYS messages based on context.

---

## ERR (Errors)

Errors are human-readable:

W0|ERR|server|@pk:A|BASE64("user offline")

No numeric error codes. The client simply displays the message.

---

## PING (Keepalive)

W0|PING|pk:A|*|-

Relay may respond with another PING or ignore. Used to keep NAT bindings alive.

---

## Implementation Notes

- Parsing/encoding treats DATA as Base64 for all message types except PING.
- For PING, DATA must be the literal "-" (no payload).
- The only supported protocol version is "W0".

---

## Panic Semantics

/panic is a client-side operation.

On /panic, the client:
- Wipes all cryptographic material from memory
- Closes the connection immediately
- Sends no final message

Relay behavior:
- Sees disconnect
- Automatically drops all in-memory state

---

## Threat Model

### Protects Against
- Relay reading message content
- Message persistence
- Replay from relay storage

### Does NOT Protect Against
- Compromised client
- Traffic analysis or metadata leakage
- Offline delivery loss

This is intentional.

---

## Non-Goals

WIPE-MINI explicitly does NOT support:
- Message history
- Offline delivery
- Multi-device sync
- Read receipts
- Typing indicators
- Account recovery

---

## Summary

WIPE-MINI is:
- Smaller than IRCv3
- Simpler than XMPP
- Honest about privacy
- Designed for ephemeral communication

> If it was not delivered, it never existed.
