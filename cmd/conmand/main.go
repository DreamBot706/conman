package main

import (
	"net"
	"log"
	"flag"
	"os"
	"context"
	"path/filepath"

	"google.golang.org/grpc"
	"github.com/DreamBot706/conman/internal/config"
	"github.com/DreamBot706/conman/internal/api"
	"github.com/DreamBot706/conman/internal/version"
)

type server struct{
	api.UnimplementedConmanServer
}

func (s *server) Version(ctx context.Context, req *api.VersionRequest) (*api.VersionResponse, error) {
	info := version.Get()
	return &api.VersionResponse{
		DaemonVersion: info.Version,
		RuntimeName: info.RunTime,
		RuntimeVersion: info.RunTimeVersion,
	}, nil
}

func main() {
	// Load env variables
	cfg := config.Load()

	// Code to handle version flag
	versionFlag := flag.Bool("version", false,  "Print version to console")
	flag.Parse()
	if *versionFlag {
		version.ServerPrintVersion()
		os.Exit(0)
	}

	if err := os.MkdirAll( filepath.Dir(cfg.SocketPath), 0o755); err != nil { log.Fatalf("failed to create socket directory: %v", err) }
	if err := os.RemoveAll(cfg.SocketPath); err != nil { log.Fatalf("failed to remove existing socket: %v", err) }

	listener, err := net.Listen("unix", cfg.SocketPath)
	if err != nil { panic(err) }
	defer listener.Close()
	defer os.Remove(cfg.SocketPath)

	s := grpc.NewServer()
	api.RegisterConmanServer(s, &server{})

	log.Printf("gRPC server listening on %v\n", cfg.SocketPath)
	if err := s.Serve(listener); err != nil { log.Fatalf("failed to serve: %v", err) }
}