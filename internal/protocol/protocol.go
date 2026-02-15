package protocol

import (
	"errors"
	"strings"
)

// CommandType represents a parsed command verb.
type CommandType string

const (
	CommandHelp   CommandType = "HELP"
	CommandList   CommandType = "LIST"
	CommandJoin   CommandType = "JOIN"
	CommandWho    CommandType = "WHO"
	CommandMsg    CommandType = "MSG"
	CommandQuit   CommandType = "QUIT"
	CommandNick   CommandType = "NICK"
	CommandStatus CommandType = "STATUS"
	CommandDirect CommandType = "DIRECT"
	CommandAccept CommandType = "ACCEPT"
	CommandIgnore CommandType = "IGNORE"
	CommandPanic  CommandType = "PANIC"
)

// Command is a logical representation of a client request.
type Command struct {
	Type CommandType
	Args []string
	Raw  string
}

// Message is the server-side broadcast payload.
type Message struct {
	Room   string
	Sender string
	Text   string
}

// Parser converts input lines into commands.
type Parser interface {
	ParseLine(line string) (Command, error)
}

// Formatter renders messages for client display.
type Formatter interface {
	FormatMessage(msg Message) string
}

// DefaultParser implements a minimal line-based parser.
type DefaultParser struct{}

// ParseLine converts a raw input line into a Command.
func (DefaultParser) ParseLine(line string) (Command, error) {
	return ParseLine(line)
}

// ParseLine is a helper that parses a line into a Command.
func ParseLine(line string) (Command, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return Command{}, errors.New("empty line")
	}

	if !strings.HasPrefix(trimmed, "/") {
		return Command{
			Type: CommandMsg,
			Args: []string{trimmed},
			Raw:  line,
		}, nil
	}

	parts := strings.Fields(trimmed)
	verb := strings.TrimPrefix(parts[0], "/")
	args := []string{}
	if len(parts) > 1 {
		rest := strings.TrimSpace(strings.TrimPrefix(trimmed, parts[0]))
		if rest != "" {
			args = []string{rest}
		}
	}

	switch strings.ToLower(verb) {
	case "help":
		return Command{Type: CommandHelp, Args: args, Raw: line}, nil
	case "list":
		return Command{Type: CommandList, Args: args, Raw: line}, nil
	case "join":
		return Command{Type: CommandJoin, Args: args, Raw: line}, nil
	case "who":
		return Command{Type: CommandWho, Args: args, Raw: line}, nil
	case "msg":
		return Command{Type: CommandMsg, Args: args, Raw: line}, nil
	case "quit":
		return Command{Type: CommandQuit, Args: args, Raw: line}, nil
	case "nick":
		return Command{Type: CommandNick, Args: args, Raw: line}, nil
	case "status":
		return Command{Type: CommandStatus, Args: args, Raw: line}, nil
	case "direct":
		return Command{Type: CommandDirect, Args: args, Raw: line}, nil
	case "accept":
		return Command{Type: CommandAccept, Args: args, Raw: line}, nil
	case "ignore":
		return Command{Type: CommandIgnore, Args: args, Raw: line}, nil
	case "panic":
		return Command{Type: CommandPanic, Args: args, Raw: line}, nil
	default:
		return Command{}, errors.New("unknown command")
	}
}

// DefaultFormatter renders messages for client display.
type DefaultFormatter struct{}

// FormatMessage renders a message for display.
func (DefaultFormatter) FormatMessage(msg Message) string {
	return FormatMessage(msg)
}

// FormatMessage is a helper to format a message.
func FormatMessage(msg Message) string {
	if msg.Room == "" {
		return msg.Sender + ": " + msg.Text
	}
	return "[" + msg.Room + "] " + msg.Sender + ": " + msg.Text
}
