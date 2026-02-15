package logging

import (
	"log"
	"os"
	"strings"
)

// New creates a component-scoped logger.
func New(component string) *log.Logger {
	prefix := ""
	if component != "" {
		prefix = "[" + component + "] "
	}
	return log.New(os.Stdout, prefix, log.LstdFlags)
}

// DevMode reports whether action logs should be enabled.
func DevMode() bool {
	env := strings.ToLower(os.Getenv("TMSG_ENV"))
	if env == "dev" {
		return true
	}
	return os.Getenv("TMSG_DEV") == "1"
}
