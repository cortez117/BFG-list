// Package auth holds the small pieces of logging in that have nothing to do with
// HTTP or the database: hashing passwords and making session tokens.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// cost is how much work one hash takes: each +1 doubles it. It is meant to be slow
// enough (about a quarter of a second) to make guessing passwords expensive.
const cost = 12

// MaxPasswordBytes is the most bcrypt reads of a password. It ignores the rest, so
// longer ones must be refused rather than quietly shortened.
const MaxPasswordBytes = 72

// HashPassword returns a bcrypt hash. The hash holds its own random salt and cost,
// so the result is all that has to be stored.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// A hash of something nobody knows, for CheckPassword to spend time on.
var dummyHash = sync.OnceValue(func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("not a real password"), cost)
	if err != nil {
		panic(err) // only a bad cost can fail, and cost is a constant
	}
	return hash
})

// CheckPassword says whether the password matches the stored hash. A nil hash
// (no such user, or an account with no password) never matches, but still costs
// the same time, so that how long a login takes does not reveal which usernames
// exist.
func CheckPassword(hash *string, password string) bool {
	if hash == nil {
		_ = bcrypt.CompareHashAndPassword(dummyHash(), []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(*hash), []byte(password)) == nil
}

// NewToken makes a random session token for the browser, and the hash of it to
// store. 32 random bytes cannot be guessed, so a fast hash is enough here, unlike
// for passwords.
func NewToken() (token string, hash []byte, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("make token: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, HashToken(token), nil
}

// HashToken is what is stored in place of a token.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
