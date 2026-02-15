package client

import (
	"errors"
	"os"
	"regexp"
	"strings"
)

const defaultProfile = "default"

var profilePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func resolveProfile(cliProfile string) (string, error) {
	profile := strings.TrimSpace(cliProfile)
	if profile == "" {
		profile = strings.TrimSpace(os.Getenv("WIPE_PROFILE"))
	}
	if profile == "" {
		profile = defaultProfile
	}
	if !profilePattern.MatchString(profile) {
		return "", errors.New("invalid profile name (use letters, numbers, '_' or '-')")
	}
	return profile, nil
}
