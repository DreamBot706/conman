package cli

import (
	"github.com/spf13/cobra"
	"github.com/DreamBot706/conman/internal/version"
)

var versionCmd = &cobra.Command{
	Use: "version",
	Short: "Print version info for conman",
	Run: func(cmd *cobra.Command, args []string){
		version.ClientPrintVersion()
	},
}

func init(){
	rootCmd.AddCommand(versionCmd)
}