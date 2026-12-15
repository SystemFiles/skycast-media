package redact

import (
	"bytes"
	"testing"
)

func TestApplyRemovesSecretFieldsAndValues(t *testing.T) {
	in := []byte(`{"instanceName":"Sonarr","apiKey":"sonarr-test-key-value","nested":[{"password":"hunter2hunter2","host":"news.example"}]}`)
	got := New([]string{"sonarr-test-key-value", "hunter2hunter2"}).Apply(in)
	for _, leak := range []string{"apiKey", "password", "sonarr-test-key-value", "hunter2hunter2"} {
		if bytes.Contains(got, []byte(leak)) {
			t.Fatalf("result contains %s: %s", leak, got)
		}
	}
	if !bytes.Contains(got, []byte("Sonarr")) || !bytes.Contains(got, []byte("news.example")) {
		t.Fatalf("dropped plain fields: %s", got)
	}
}

func TestShortSecretIsNotUsedAsASubstringReplace(t *testing.T) {
	got := New([]string{"a"}).Apply([]byte(`{"name":"data"}`))
	if !bytes.Contains(got, []byte("data")) {
		t.Fatalf("short secret rewrote the body: %s", got)
	}
}

func TestSecretField(t *testing.T) {
	if !SecretField("api_key") || !SecretField("NZBKey") || !SecretField("PlexOnlineToken") {
		t.Fatal("expected secret fields")
	}
	if SecretField("instanceName") || SecretField("host") || SecretField("bypass") {
		t.Fatal("plain field treated as secret")
	}
}
