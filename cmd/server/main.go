package main

import (
	"log"

	"github.com/AlexDigitalART/users-service/internal/database"
	"github.com/AlexDigitalART/users-service/internal/transport/grpc"
	"github.com/AlexDigitalART/users-service/internal/user"
)

func main() {
	database.InitDB()
	repo := user.NewRepository(database.DB)
	svc := user.NewService(repo)

	if err := grpc.RunGRPC(svc); err != nil {
		log.Fatalf("gRPC сервер завершился с ошибкой: %v", err)
	}
}
