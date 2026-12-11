package auth

import (
	"bytes"
	"strings"
	"testing"
)

func TestPasswords(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(hash, "correct horse") {
		t.Error("the hash contains the password")
	}
	if !CheckPassword(&hash, "correct horse") || CheckPassword(&hash, "correct hors") {
		t.Error("the right password must match and a wrong one must not")
	}
	// An account with no password never matches, whatever is given.
	if CheckPassword(nil, "") || CheckPassword(nil, "anything") {
		t.Error("a missing hash matched")
	}

	other, _ := HashPassword("correct horse")
	if other == hash {
		t.Error("two hashes of one password were equal, so there is no salt")
	}
}

func TestTokens(t *testing.T) {
	token, hash, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	again, _, _ := NewToken()

	if token == again || len(token) < 40 {
		t.Errorf("tokens must be long and different: %q, %q", token, again)
	}
	if !bytes.Equal(hash, HashToken(token)) || bytes.Contains(hash, []byte(token)) {
		t.Error("the stored hash must come from the token, and not be it")
	}
}
