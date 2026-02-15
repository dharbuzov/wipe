package client

import (
	"errors"
	"net"
	"strconv"
	"strings"
)

const DEFAULT_PORT = "7331"

func isConnectCommand(line string) bool {
	trimmed := strings.TrimSpace(line)
	lower := strings.ToLower(trimmed)
	return strings.HasPrefix(lower, "/connect")
}

func parseConnectArg(line string) (string, error) {
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return "", errors.New("usage: /connect <host>")
	}
	return normalizeAddress(parts[1])
}

func normalizeAddress(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("invalid address")
	}

	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "wipe://") {
		trimmed = trimmed[len("wipe://"):]
	}
	if idx := strings.Index(trimmed, "/"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	if trimmed == "" {
		return "", errors.New("invalid address")
	}

	if strings.Contains(trimmed, ":") {
		host, port, err := net.SplitHostPort(trimmed)
		if err != nil || host == "" {
			return "", errors.New("invalid address")
		}
		if !validPort(port) {
			return "", errors.New("invalid port")
		}
		return host + ":" + port, nil
	}

	return trimmed + ":" + DEFAULT_PORT, nil
}

func validPort(port string) bool {
	n, err := strconv.Atoi(port)
	if err != nil {
		return false
	}
	return n >= 1 && n <= 65535
}
