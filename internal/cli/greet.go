package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var shout bool

var greetCmd = &cobra.Command{
	Use: "greet [name]",
	Short: "Greet a user",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		msg := fmt.Sprintf("Hello, %s!", args[0])
		if shout { msg = strings.ToUpper(msg) }
		fmt.Println(msg)
	},
}

func init(){
	rootCmd.AddCommand(greetCmd)
	greetCmd.Flags().BoolVarP(&shout, "shout", "s", false, "Print greeting in uppercase")
}