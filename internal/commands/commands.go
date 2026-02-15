package commands

import (
	"errors"
	"strings"
)

// Type represents a parsed command verb.
type Type string

const (
	CommandHelp   Type = "HELP"
	CommandMsg    Type = "MSG"
	CommandQuit   Type = "QUIT"
	CommandNick   Type = "NICK"
	CommandStatus Type = "STATUS"
	CommandDirect Type = "DIRECT"
	CommandAccept Type = "ACCEPT"
	CommandIgnore Type = "IGNORE"
	CommandPanic  Type = "PANIC"
)

// Command is a logical representation of a client request.
type Command struct {
	Type Type
	Args []string
	Raw  string
}

// Parser converts input lines into commands.
type Parser interface {
	ParseLine(line string) (Command, error)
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
