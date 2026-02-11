package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

type RefreshToken struct {
	Plain  string
	Hash   string
	Expire time.Time
}

var (
	RefreshTokenLength int = 32
)

func NewRandomToken(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func NewRefreshToken(ttl time.Duration) (*RefreshToken, error) {
	plain, err := NewRandomToken(RefreshTokenLength)
	if err != nil {
		return nil, err
	}
	hash := HashToken(plain)
	return &RefreshToken{
		Plain:  plain,
		Hash:   hash,
		Expire: time.Now().Add(ttl),
	}, nil
}
