package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/DreamBot706/conman/internal/api"
	"github.com/DreamBot706/conman/internal/version"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:          "version",
	Short:        "Print version info for conman",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, _ []string) error {
		out := cmd.OutOrStdout()
		version.ClientPrintVersion(out)

		client, cleanup, err := GrpcConmanClient()
		if err != nil {
			return fmt.Errorf("connect to conmand: %w", err)
		}
		defer cleanup()

		ctx, cancel := context.WithTimeout(cmd.Context(), time.Second)
		defer cancel()
		res, err := client.Version(ctx, &api.VersionRequest{})
		if err != nil {
			return fmt.Errorf("get conmand version: %w", err)
		}

		fmt.Fprintln(out, "\nServer (Daemon):")
		fmt.Fprintf(out, "  Daemon Version:   %s\n", res.GetDaemonVersion())
		fmt.Fprintf(out, "  RunTime:          %s\n", res.GetRuntimeName())
		fmt.Fprintf(out, "  RunTime Version:  %s\n", res.GetRuntimeVersion())
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
