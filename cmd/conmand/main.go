package main

import (
	"net"
	"log"
	"flag"
	"fmt"
	"os"
	"context"
	"path/filepath"

	"google.golang.org/grpc"
	"github.com/DreamBot706/conman/internal/config"
	"github.com/DreamBot706/conman/internal/api"
	"github.com/DreamBot706/conman/internal/version"
)

type server struct {
	api.UnimplementedConmanServer
	versionInfo version.Info
}

func (s *server) Version(ctx context.Context, req *api.VersionRequest) (*api.VersionResponse, error) {
	info := s.versionInfo
	return &api.VersionResponse{
		DaemonVersion: info.Version,
		RuntimeName: info.RunTime,
		RuntimeVersion: info.RunTimeVersion,
	}, nil
}

func main() {
	// Code to handle version flag
	versionFlag := flag.Bool("version", false, "Print version to console")
	flag.Parse()
	if *versionFlag {
		version.ServerPrintVersion()
		return
	}

	cfg, err := config.Load()
	if err != nil { exitWithError(err, 1) }
	if err := os.MkdirAll(filepath.Dir(cfg.SocketPath), 0o755); err != nil { exitWithError(fmt.Errorf("create socket directory: %w", err), 1) }
	if err := os.RemoveAll(cfg.SocketPath); err != nil { exitWithError(fmt.Errorf("remove existing socket: %w", err), 1) }

	listener, err := net.Listen("unix", cfg.SocketPath)
	if err != nil { exitWithError(fmt.Errorf("listen on socket: %w", err), 2) }
	defer listener.Close()
	defer os.Remove(cfg.SocketPath)

	s := grpc.NewServer()
	api.RegisterConmanServer(s, &server{versionInfo: version.GetServer()})

	log.Printf("gRPC server listening on %v\n", cfg.SocketPath)
	if err := s.Serve(listener); err != nil { exitWithError(fmt.Errorf("serve gRPC: %w", err), 1) }
}

func exitWithError(err error, code int) {
	fmt.Fprintln(os.Stderr, "Error:", err)
	os.Exit(code)
}
