// Package xdg resolves Agent Board directories per the XDG base dir spec.
package xdg

import (
	"os"
	"path/filepath"
)

func dataHome() (string, error) {
	if v := os.Getenv("XDG_DATA_HOME"); v != "" {
		if filepath.IsAbs(v) {
			return filepath.Join(v, "agent-board"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "agent-board"), nil
}

func stateHome() (string, error) {
	if v := os.Getenv("XDG_STATE_HOME"); v != "" {
		if filepath.IsAbs(v) {
			return filepath.Join(v, "agent-board"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "agent-board"), nil
}

// DataDir is $XDG_DATA_HOME/agent-board (created on first use).
func DataDir() (string, error) {
	dir, err := dataHome()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// StateDir is $XDG_STATE_HOME/agent-board (created on first use).
func StateDir() (string, error) {
	dir, err := stateHome()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}