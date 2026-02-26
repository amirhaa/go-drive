package token

import (
	"context"
	"drive-auth/internal/service"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	UnimplementedTokenServiceServer
	tokenService *service.TokenService
}

func NewTokenServer(tokenService *service.TokenService) *Server {
	return &Server{
		tokenService: tokenService,
	}
}

func (s *Server) Validate(ctx context.Context, request *ValidateRequest) (*ValidateResponse, error) {
	uuid, err := s.tokenService.ValidateToken(request.Token, service.TokenAccessType)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "could not validate access token")
	}

	return &ValidateResponse{Ok: true, Uuid: uuid}, nil
}

func (s *Server) Refresh(ctx context.Context, request *RefreshRequest) (*RefreshResponse, error) {
	token, refreshToken, err := s.tokenService.RevokeRefreshToken(request.RefreshToken)
	if err != nil {
		slog.With("error", err).Debug("could not revoke refresh token")
		return nil, status.Error(codes.Unauthenticated, "could not revoke refresh token")
	}

	return &RefreshResponse{
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}
