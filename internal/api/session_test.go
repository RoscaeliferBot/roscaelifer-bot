package api

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestHashTokenReturnsRawSHA256(t *testing.T) {
	token := "example-session-token"
	got := hashToken(token)
	want := sha256.Sum256([]byte(token))

	if len(got) != sha256.Size {
		t.Fatalf("hash length = %d, want %d", len(got), sha256.Size)
	}
	if !bytes.Equal(got, want[:]) {
		t.Fatal("hashToken() does not match the raw SHA-256 digest")
	}
}
