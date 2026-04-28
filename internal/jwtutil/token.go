package jwtutil

import (
	"errors"
	"time"

	"soal-test-tahap-2-rest-api-golang/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	UserID      uuid.UUID `json:"sub"`
	TokenType   string    `json:"typ"` // access | refresh
	PhoneNumber string    `json:"phone"`
	jwt.RegisteredClaims
}

func NewAccessToken(cfg config.Config, userID uuid.UUID, phone string) (string, error) {
	return sign(cfg, userID, phone, "access", cfg.JWTAccessTTL)
}

func NewRefreshToken(cfg config.Config, userID uuid.UUID, phone string) (string, error) {
	return sign(cfg, userID, phone, "refresh", cfg.JWTRefreshTTL)
}

func sign(cfg config.Config, userID uuid.UUID, phone, typ string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:      userID,
		TokenType:   typ,
		PhoneNumber: phone,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(cfg.JWTSecret))
}

func ParseAccessToken(cfg config.Config, tokenStr string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, ErrInvalidToken
	}
	if claims.TokenType != "access" {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
