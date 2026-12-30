package cli

import (
	"os"

	"github.com/DreamBot706/conman/internal/api"
	"github.com/DreamBot706/conman/internal/config"
	"github.com/DreamBot706/conman/internal/version"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func GrpcConmanClient() (api.ConmanClient, func(), error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(
		"unix:///"+cfg.SocketPath,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		return nil, nil, err
	}

	return api.NewConmanClient(conn), func() { conn.Close() }, nil
}

var rootCmd = &cobra.Command{
	Use:     "conman",
	Short:   "CLI for communicating with conmand",
	Long:    "This CLI communicates with conmand which is a daemon that can manage containers using runc",
	Version: version.Get().Version,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
