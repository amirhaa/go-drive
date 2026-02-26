package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Define your secret keys (In production, use environment variables!)
var accessSecret = []byte("@b!My0AB3F7@CTRd9v7#7ReHfkrq&bhr")
var refreshSecret = []byte("Q*@7jd5t7pa8%N$uvpaw6!ww3XFbBPJ6")

type Claims struct {
	Uuid string `json:"uuid"`
	jwt.RegisteredClaims
}

// GenerateTokens creates both the Access and Refresh tokens
func GenerateTokens(uuid string) (string, string, error) {
	// 1. Create Access Token (Short-lived)
	accessToken, err := generateToken(uuid, accessSecret, time.Hour*1)
	if err != nil {
		return "", "", err
	}

	// 2. Create Refresh Token (Long-lived)
	refreshToken, err := generateToken(uuid, refreshSecret, time.Hour*24*30)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func generateToken(uuid string, secret []byte, expiry time.Duration) (string, error) {
	claims := &Claims{
		Uuid: uuid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return accessSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("could not parse token with claims: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}

func ValidateRefreshToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return refreshSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("could not parse refresh token with claims: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}
