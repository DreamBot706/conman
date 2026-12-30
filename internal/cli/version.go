package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/DreamBot706/conman/internal/version"
)

var versionCmd = &cobra.Command{
	Use: "version",
	Short: "Print version info for conman",
	Run: func(cmd *cobra.Command, args []string){
		info := version.Get()
		fmt.Println("Client: ")
		fmt.Printf("  Version:     %s\n", info.Version)
		fmt.Printf("  API Version: %s\n", info.APIVersion)
		fmt.Printf("  Go Version:  %s\n", info.GoVersion)
		fmt.Printf("  Commit:      %s\n", info.GitCommit)
		fmt.Printf("  Build Date:  %s\n", info.Date)
	},
}

// Server (Daemon):
//  Version:     v1.4.0
//  API version: 1.2
//  Go version:  go1.23.0
//  Git commit:  f9e8d7c

func init(){
	rootCmd.AddCommand(versionCmd)
}