package cli

import(
	"os"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"github.com/DreamBot706/conman/internal/config"
	"github.com/DreamBot706/conman/internal/api"
)

var cfg = config.Load()

func GrpcConmanClient() (api.ConmanClient, func(), error){
	conn, err := grpc.NewClient(
		"unix:///" + cfg.SocketPath,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil { return nil, nil, err }

	return api.NewConmanClient(conn), func() { conn.Close() }, nil
}

var rootCmd = &cobra.Command{
	Use: "conman",
	Short: "CLI for communicating with conmand",
	Long: "This CLI communicates with conmand which is a daemon that can manage containers using runc",
}

func Execute(){
	if err := rootCmd.Execute(); err != nil { os.Exit(1) }
}