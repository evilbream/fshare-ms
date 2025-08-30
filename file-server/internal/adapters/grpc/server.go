package grpc

import (
	"fileserver/internal/ports"
	"fmt"
	"log"
	"net"

	"github.com/evilbream/proto/golang/fs"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Adapter struct {
	api  ports.FileserverAPI // api dependency
	port int                 // grpc port
	fs.UnimplementedFileServerServer
}

func NewAdapter(api ports.FileserverAPI, port int) *Adapter {
	return &Adapter{
		api:  api,
		port: port,
	}
}

func (a *Adapter) Run() {
	var err error

	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		log.Fatalf("failed to listen on port %d: %v", a.port, err)
	}
	grpcServer := grpc.NewServer()
	fs.RegisterFileServerServer(grpcServer, a)
	// enable reflection to make grpc url
	reflection.Register(grpcServer)

	log.Printf("Starting gRPC server on port %d", a.port)
	if err := grpcServer.Serve(listen); err != nil {
		log.Fatalf("failed to serve grpc on port %d: %v", a.port, err)
	}

}
