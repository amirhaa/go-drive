package service

import (
	"drive-auth/internal/repository"
	"drive-auth/internal/utils"
	"fmt"
	"log/slog"

	uuid "github.com/satori/go.uuid"
)

type TokenType int

func (t TokenType) String() string {
	if t == 1 {
		return "Access Token Type"
	} else {
		return "Refresh Token Type"
	}
}

const TokenAccessType = TokenType(1)
const TokenRefreshType = TokenType(2)

type TokenService struct {
	tokenRepository *repository.TokenRepository
}

func NewTokenService(tokenRepository *repository.TokenRepository) *TokenService {
	return &TokenService{tokenRepository}
}

func (t *TokenService) ValidateToken(token string, tokenType TokenType) (uuid string, err error) {
	if tokenType == TokenAccessType {
		claim, err := utils.ValidateAccessToken(token)
		if err != nil {
			return "", fmt.Errorf("could not validate access token: %w", err)
		}

		slog.Info("successfully validated user's token", "user", claim.Uuid)
		return claim.Uuid, nil
	}

	if tokenType == TokenRefreshType {
		claim, err := utils.ValidateRefreshToken(token)
		if err != nil {
			return "", fmt.Errorf("could not validate refresh token: %w", err)
		}

		slog.Info("successfully validated user's refresh token", "user", claim.Uuid)
		return claim.Uuid, nil
	}

	return "", fmt.Errorf("could not validated token, invalid tokenType: %s", tokenType)
}

func (t *TokenService) RevokeRefreshToken(_refreshToken string) (token, refreshToken string, err error) {
	_uuid, err := t.ValidateToken(_refreshToken, TokenRefreshType)
	if err != nil {
		return "", "", fmt.Errorf("could not validate refresh token: %w", err)
	}

	u, err := uuid.FromString(_uuid)
	if err != nil {
		return "", "", fmt.Errorf("could not get uuid from string: %w", err)
	}

	err = t.tokenRepository.DeleteToken(u, _refreshToken)
	if err != nil {
		slog.With("user", _uuid).
			With("error", err).
			Error("could not delete refresh in revoke")

		return "", "", fmt.Errorf("could not delete refresh token: %w", err)
	}

	token, refreshToken, err = utils.GenerateTokens(_uuid)
	if err != nil {
		slog.With("error", err).
			With("user", _uuid).
			Error("could not generate access and refresh tokens")

		return "", "", fmt.Errorf("could not generate access and refresh tokens: %w", err)
	}

	return
}
