package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jj-stack",
	Short: "Stacked PRs for Jujutsu + Bitbucket Data Center",
	Long: `jj-stack automates the creation and management of stacked pull requests
on Bitbucket Data Center when using Jujutsu (jj) as the version control system.

Commands:
  init    Initialize configuration for the repository
  status  Show local stack with PR links and status
  push    Push the stack and create/update PRs
  sync    Pull latest trunk and rebase the stack`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(pushCmd)
	rootCmd.AddCommand(syncCmd)
}
