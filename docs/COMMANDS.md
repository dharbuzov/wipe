# Commands (Client)

All commands are entered in the client terminal.

## Connection

- /connect <host>
  - Examples:
    - /connect localhost
    - /connect 1.2.3.4
    - /connect wipe://relay.example.com
  - If no port is provided, :7331 is appended.

## Identity

- /nick <name>
  - Change nickname at any time.
- /id
  - Print your identity fingerprint, public keys, and WIPE token.
- /trust <wipe-token> <alias>
  - Add a trusted peer using a WIPE token.
- /trusted
  - List trusted peers and aliases.
- /whois <alias>
  - Show full details for a trusted alias.

## Messaging

- <plain text>
  - Rejected (rooms are disabled; direct messages only).
- /msg @pk:<fingerprint> <text>
  - Direct message (DM). Delivered only to sender and target.
- @pk:<fingerprint> <text>
  - Direct message (DM). Delivered only to sender and target.
- /msg @alias <text>
  - Direct message (DM) using a trusted alias.
- @alias <text>
  - Direct message (DM) using a trusted alias.

## Direct intent

- /direct <nickname>
  - Send intent to start a direct conversation.
- /accept <nickname>
  - Accept a direct request.
- /ignore <nickname>
  - Ignore a direct request.

## Presence

- /status <value>
  - Set a short status line.

## Safety

- /panic
  - Wipe the client's state and disconnect immediately.

## Help / Exit

- /help
  - Show commands.
- /quit
  - Disconnect.
