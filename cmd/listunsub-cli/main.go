package main

import (
	"fmt"
	"os"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/commands"

	"github.com/spf13/cobra"
)

const version = "0.8.0"

var rootCmd = &cobra.Command{
	Use:   "listunsub-cli",
	Short: "Scan your inbox and list senders with unsubscribe support",
	Long: `listunsub-cli connects to your email inbox, scans for List-Unsubscribe
headers, and lists senders along with their one-click unsubscribe support.

Everything runs locally. No data leaves your machine.`,
	Version: version,
}

func init() {
	rootCmd.AddCommand(commands.NewSetupCmd())
	rootCmd.AddCommand(commands.NewListCmd())
	rootCmd.AddCommand(commands.NewConfigCmd())
	rootCmd.AddCommand(commands.NewUnsubscribeCmd())
	rootCmd.AddCommand(commands.NewCleanCmd())
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
