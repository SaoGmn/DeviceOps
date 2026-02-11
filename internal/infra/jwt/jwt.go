package jwtinfra

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secret []byte
}

func NewJWTManager(secret string) *JWTManager {
	return &JWTManager{secret: []byte(secret)}
}

func (m *JWTManager) NewAccessToken(userID int64) (string, error) {
	tokenClaims := TokenClaims{
		Uid: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, tokenClaims)
	tokenStr, err := token.SignedString(m.secret)
	if err != nil {
		return "", err
	}
	return tokenStr, nil
}

type TokenClaims struct {
	jwt.RegisteredClaims
	Uid int64
}
