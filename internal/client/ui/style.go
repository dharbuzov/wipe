package ui

import (
	"os"
	"strings"
)

const (
	colorReset   = "\x1b[0m"
	colorDim     = "\x1b[2m"
	colorRed     = "\x1b[31m"
	colorGreen   = "\x1b[32m"
	colorYellow  = "\x1b[33m"
	colorBlue    = "\x1b[34m"
	colorMagenta = "\x1b[35m"
	colorCyan    = "\x1b[36m"
	colorBold    = "\x1b[1m"
)

func isTTYStdout() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func colorEnabled(forceOn bool, forceOff bool) bool {
	if forceOff {
		return false
	}
	if strings.TrimSpace(os.Getenv("NO_COLOR")) != "" {
		return false
	}
	if forceOn {
		return true
	}
	return isTTYStdout()
}

func colorize(enabled bool, color string, text string) string {
	if !enabled || color == "" {
		return text
	}
	return color + text + colorReset
}
