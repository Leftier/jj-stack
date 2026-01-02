package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/leftier/jj-stack/internal/config"
	"github.com/leftier/jj-stack/internal/jj"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Pull latest trunk and rebase the stack",
	Long: `Fetches the latest changes from the remote and rebases the current
stack onto the updated trunk branch.`,
	RunE: runSync,
}

func runSync(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := config.Load(".jj-stack.toml")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	trunk := cfg.Defaults.Trunk

	// Fetch
	fmt.Println("📥 Fetching from remote...")
	if err := jj.GitFetch(); err != nil {
		return fmt.Errorf("failed to fetch: %w", err)
	}
	fmt.Println("✅ Fetched latest changes")

	// Rebase
	fmt.Printf("\n🔄 Rebasing onto %s...\n", trunk)
	if err := jj.Rebase(trunk); err != nil {
		fmt.Println("\n⚠️  Rebase encountered conflicts!")
		fmt.Println("   Resolve conflicts and run:")
		fmt.Println("   jj resolve")
		fmt.Println("   jj stack push")
		return err
	}
	fmt.Println("✅ Rebased successfully")

	fmt.Println("\n💡 Tip: Run 'jj stack push' to update your PRs")

	return nil
}
