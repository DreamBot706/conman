package main

import (
	"fmt"
	"net"
	"log"
	"flag"
	"os"
	"context"
	"path/filepath"

	"google.golang.org/grpc"
	"github.com/DreamBot706/conman/internal/api"
	"github.com/DreamBot706/conman/internal/version"
)

type server struct{
	api.UnimplementedConmanServer
}

func (s *server) SayHello(ctx context.Context, req *api.HelloRequest) (*api.HelloReply, error) {
	log.Printf("Received: %s", req.GetName())
	return &api.HelloReply{
		Message: fmt.Sprintf("Hello, %s!", req.GetName()),
	}, nil
}

func main() {
	// Code to handle version flag
	versionFlag := flag.Bool("version", false,  "Print version to console")
	flag.Parse()
	if *versionFlag {
		version.ServerPrintVersion()
		os.Exit(0)
	}

	socketPath := "/run/conman.sock"
	if err := os.MkdirAll( filepath.Dir(socketPath), 0o755); err != nil { log.Fatalf("failed to create socket directory: %v", err) }
	if err := os.RemoveAll(socketPath); err != nil { log.Fatalf("failed to remove existing socket: %v", err) }

	listener, err := net.Listen("unix", socketPath)
	if err != nil { panic(err) }
	defer listener.Close()
	defer os.Remove(socketPath)

	s := grpc.NewServer()
	api.RegisterConmanServer(s, &server{})

	fmt.Println("Hello World ka shira!")
}