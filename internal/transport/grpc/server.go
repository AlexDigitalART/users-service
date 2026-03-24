package grpc

import (
	"log"
	"net"

	userpb "github.com/AlexDigitalART/project-protos/proto/users"
	"github.com/AlexDigitalART/users-service/internal/user"
	"google.golang.org/grpc"
)

func RunGRPC(svc *user.Service) error {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		return err
	}

	grpcSrv := grpc.NewServer()

	handler := NewHandler(svc)
	userpb.RegisterUserServiceServer(grpcSrv, handler)

	log.Println("gRPC сервер запущен на порту :50051")

	return grpcSrv.Serve(listener)
}
