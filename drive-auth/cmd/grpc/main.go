package main

import (
	"drive-auth/internal/grpc"
	"log/slog"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	grpc.StartGrpcServer()
}
