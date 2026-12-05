package x6harness

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
)

// A verifier is the RFC 7636 unreserved set, 43 to 128 characters.
const (
	verifierMin = 43
	verifierMax = 128
)

// NewVerifier is a PKCE verifier. 32 random bytes encode to 43 characters.
func NewVerifier() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

// ChallengeS256 is the S256 challenge for verifier. plain is not used.
func ChallengeS256(verifier string) (string, error) {
	if err := checkVerifier(verifier); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func checkVerifier(v string) error {
	if len(v) < verifierMin || len(v) > verifierMax {
		return fmt.Errorf("harness.pkce_mismatch")
	}
	for _, c := range v {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-', c == '.', c == '_', c == '~':
		default:
			return fmt.Errorf("harness.pkce_mismatch")
		}
	}
	return nil
}

// NewState is the value the loopback callback must echo.
func NewState() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

// StateOK reports whether got is the state this login sent.
func StateOK(got, want string) bool {
	if got == "" || want == "" || len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
