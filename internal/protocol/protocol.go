package protocol

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// Version is the only supported WIPE-MINI protocol version.
const Version = "W0"

// Type represents a WIPE-MINI message type.
type Type string

const (
	TypeHello Type = "HELLO"
	TypeMsg   Type = "MSG"
	TypeSys   Type = "SYS"
	TypeErr   Type = "ERR"
	TypePing  Type = "PING"
)

var allowedTypes = map[Type]struct{}{
	TypeHello: {},
	TypeMsg:   {},
	TypeSys:   {},
	TypeErr:   {},
	TypePing:  {},
}

// Message maps 1:1 to WIPE-MINI fields: W0|TYPE|FROM|TO|DATA.
type Message struct {
	Version string
	Type    Type
	From    string
	To      string
	Data    string
}

// ParseLine parses a WIPE-MINI line into a Message.
func ParseLine(line string) (Message, error) {
	if line == "" {
		return Message{}, errors.New("empty line")
	}
	if strings.ContainsAny(line, "\r\n") {
		return Message{}, errors.New("newline not allowed")
	}

	parts := strings.Split(line, "|")
	if len(parts) != 5 {
		return Message{}, errors.New("invalid field count")
	}

	msg := Message{
		Version: parts[0],
		Type:    Type(parts[1]),
		From:    parts[2],
		To:      parts[3],
		Data:    parts[4],
	}

	if msg.Version != Version {
		return Message{}, fmt.Errorf("unsupported version: %s", msg.Version)
	}
	if _, ok := allowedTypes[msg.Type]; !ok {
		return Message{}, fmt.Errorf("invalid type: %s", msg.Type)
	}
	if err := validateData(msg.Type, msg.Data); err != nil {
		return Message{}, err
	}

	return msg, nil
}

// EncodeLine validates and encodes a Message into a WIPE-MINI line.
func EncodeLine(msg Message) (string, error) {
	if msg.Version == "" {
		msg.Version = Version
	}
	if msg.Version != Version {
		return "", fmt.Errorf("unsupported version: %s", msg.Version)
	}
	if _, ok := allowedTypes[msg.Type]; !ok {
		return "", fmt.Errorf("invalid type: %s", msg.Type)
	}
	if strings.ContainsAny(msg.From, "|\r\n") || strings.ContainsAny(msg.To, "|\r\n") {
		return "", errors.New("invalid delimiter in from/to")
	}
	if strings.ContainsAny(msg.Data, "|\r\n") {
		return "", errors.New("invalid delimiter in data")
	}
	if err := validateData(msg.Type, msg.Data); err != nil {
		return "", err
	}

	return strings.Join([]string{msg.Version, string(msg.Type), msg.From, msg.To, msg.Data}, "|"), nil
}

func validateData(msgType Type, data string) error {
	if msgType == TypePing {
		if data != "-" {
			return errors.New("PING data must be '-'")
		}
		return nil
	}
	if data == "-" {
		return errors.New("data '-' reserved for PING")
	}
	if _, err := base64.StdEncoding.DecodeString(data); err != nil {
		return errors.New("invalid base64 data")
	}
	return nil
}
