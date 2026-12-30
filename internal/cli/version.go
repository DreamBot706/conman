package cli

import (
	"fmt"
	"time"
	"context"
	"log"

	"github.com/spf13/cobra"
	"github.com/DreamBot706/conman/internal/version"
	"github.com/DreamBot706/conman/internal/api"
)

func printServerVersion(){
	client, cleanup, err := GrpcConmanClient()
	if err != nil { log.Fatalf("Could not connect: %v", err) }
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, err := client.Version(ctx, &api.VersionRequest{})
	if err != nil { log.Fatalf("Could not greet: %v", err) }

	fmt.Println("Server (Daemon): ")
	fmt.Printf("  Daemon Version:   %s\n", res.GetDaemonVersion())
	fmt.Printf("  RunTime:          %s\n", res.GetRuntimeName())
	fmt.Printf("  RunTime Version:  %s\n", res.GetRuntimeVersion())
}

var versionCmd = &cobra.Command{
	Use: "version",
	Short: "Print version info for conman",
	Run: func(cmd *cobra.Command, args []string){
		version.ClientPrintVersion()
		fmt.Println()
		printServerVersion()
	},
}

func init(){
	rootCmd.AddCommand(versionCmd)
}