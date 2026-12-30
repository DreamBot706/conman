package cli

import (
	"time"
	"context"
	"log"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"github.com/DreamBot706/conman/internal/version"
	"github.com/DreamBot706/conman/internal/api"
	"github.com/DreamBot706/conman/internal/config"
	"google.golang.org/grpc/credentials/insecure"
)

func getServerVersion(){
	cfg := config.Load()

	conn, err := grpc.NewClient(
		"unix:///" + cfg.SocketPath,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil { log.Fatalf("Could not connect with daemon: %v", err) }
	defer conn.Close()

	c := api.NewConmanClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, err := c.SayHello(ctx, &api.HelloRequest{Name: "ggboiggb"})
	if err != nil { log.Fatalf("Could not greet: %v", err) }

	log.Printf("Server response: %s", res.GetMessage())
}

var versionCmd = &cobra.Command{
	Use: "version",
	Short: "Print version info for conman",
	Run: func(cmd *cobra.Command, args []string){
		getServerVersion()
		version.ClientPrintVersion()
	},
}

func init(){
	rootCmd.AddCommand(versionCmd)
}