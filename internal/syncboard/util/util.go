package util

import (
	"bytes"
	"strings"
)

// JSONPayload returns the first JSON object or array in CLI output.
func JSONPayload(out []byte) []byte {
	startObj := bytes.IndexByte(out, '{')
	startArr := bytes.IndexByte(out, '[')
	switch {
	case startObj >= 0 && (startArr < 0 || startObj < startArr):
		return out[startObj:]
	case startArr >= 0:
		return out[startArr:]
	default:
		return out
	}
}

// Truncate shortens CLI output for errors.
func Truncate(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 240 {
		return s[:240]
	}
	return s
}