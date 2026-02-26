package user

import (
	"context"
	"drive-auth/internal/service"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	UnimplementedUserServiceServer
	userService *service.UserService
}

func NewUserServer(userService *service.UserService) *Server {
	return &Server{userService: userService}
}

func (s *Server) Register(ctx context.Context, request *RegisterRequest) (*RegisterResponse, error) {
	slog.With("username", request.Username).Info("called register api")

	output, err := s.userService.Register(request.Username, request.Password)
	if err != nil {
		slog.With("username", request.Username).Error("could not register user")
		return nil, status.Error(codes.Internal, "could not register user")
	}

	slog.With("username", request.Username).Info("successfully registered user")

	return &RegisterResponse{
		Token:        output.Token,
		RefreshToken: output.RefreshToken,
	}, nil
}

func (s *Server) Login(ctx context.Context, request *LoginRequest) (*LoginResponse, error) {
	slog.With("username", request.Username).Info("called login api")

	output, err := s.userService.Login(request.Username, request.Password)
	if err != nil {
		slog.With("username", request.Username).Error("could not login user")
		return nil, status.Error(codes.Internal, "could not login user")
	}

	return &LoginResponse{
		Token:        output.Token,
		RefreshToken: output.RefreshToken,
	}, nil
}
