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

## Rooms (optional)

- /join <room>
  - Join or create a room.
- /list
  - List known rooms.
- /who
  - List users in the current room.

Note: Room chat requires you to be in a room.

## Messaging

- <plain text>
  - Sent as /msg to the current room.
- /msg <text>
  - Send message to the current room.
- @nickname <text>
  - Direct message (DM). Delivered only to sender and target.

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
  - Wipe client state and disconnect immediately.

## Help / Exit

- /help
  - Show commands.
- /quit
  - Disconnect.
