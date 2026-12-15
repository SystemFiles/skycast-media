// Package redact removes secrets from tool results.
package redact

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

// Scrubber drops secret-shaped fields and known secret values.
type Scrubber struct {
	secrets []string
}

// New returns a scrubber for the process's secret values.
func New(secrets []string) Scrubber {
	var kept []string
	for _, s := range secrets {
		if len(s) >= 8 {
			kept = append(kept, s)
		}
	}
	return Scrubber{secrets: kept}
}

// Apply returns b with secret fields removed and known secret values replaced.
func (s Scrubber) Apply(b []byte) []byte {
	var v any
	if json.Unmarshal(b, &v) == nil {
		scrubValue(v)
		if out, err := json.Marshal(v); err == nil {
			b = out
		}
	}
	for _, secret := range s.secrets {
		b = bytes.ReplaceAll(b, []byte(secret), []byte("[redacted]"))
	}
	return b
}

// Error returns err with secret values removed from its message.
func (s Scrubber) Error(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(string(s.Apply([]byte(err.Error()))))
}

// SecretField reports whether a config field holds a credential.
func SecretField(name string) bool {
	n := strings.ToLower(name)
	n = strings.ReplaceAll(n, "_", "")
	n = strings.ReplaceAll(n, "-", "")
	switch {
	case strings.Contains(n, "apikey"),
		strings.Contains(n, "password"),
		strings.Contains(n, "secret"),
		strings.Contains(n, "token"),
		strings.Contains(n, "nzbkey"),
		n == "pass":
		return true
	default:
		return false
	}
}

func scrubValue(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			if SecretField(k) {
				delete(t, k)
				continue
			}
			scrubValue(child)
		}
	case []any:
		for _, child := range t {
			scrubValue(child)
		}
	}
}
