package cli

import(
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "conman",
	Short: "CLI for communicating with conmand",
	Long: "This CLI communicates with conmand which is a daemon that can manage containers using runc",
}

func Execute(){
	if err := rootCmd.Execute(); err != nil { os.Exit(1) }
}