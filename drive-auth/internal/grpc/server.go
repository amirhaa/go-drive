package grpc

import (
	"drive-auth/internal/grpc/pb/proto/token"
	"drive-auth/internal/grpc/pb/proto/user"
	"drive-auth/internal/platform/psql"
	"drive-auth/internal/repository"
	"drive-auth/internal/service"
	"log"
	"log/slog"
	"net"

	"google.golang.org/grpc"
)

func StartGrpcServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("could not listen tcp on port: 50051")
	}

	srv := grpc.NewServer()

	db := psql.GetDB()

	tokenRepository := repository.NewTokenRepository(db)
	userRepository := repository.NewUserRepository(db)

	tokenService := service.NewTokenService(tokenRepository)
	userService := service.NewUserService(userRepository, tokenRepository)

	tokenServer := token.NewTokenServer(tokenService)
	userServer := user.NewUserServer(userService)

	token.RegisterTokenServiceServer(srv, tokenServer)
	user.RegisterUserServiceServer(srv, userServer)

	if err := srv.Serve(lis); err != nil {
		slog.With("error", err).Error("could not serve grpc server")
	}
}
