package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/leftier/jj-stack/internal/bitbucket"
	"github.com/leftier/jj-stack/internal/config"
	"github.com/leftier/jj-stack/internal/stack"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show local stack with PR links and status",
	Long:  `Displays the current stack of commits with their PR status on Bitbucket.`,
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := config.Load(".jj-stack.toml")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Detect stack
	s, err := stack.DetectStack(cfg.Defaults.Trunk)
	if err != nil {
		return fmt.Errorf("failed to detect stack: %w", err)
	}

	if len(s.Entries) == 0 {
		fmt.Println("No commits in stack (you're on trunk)")
		return nil
	}

	// Try to connect to Bitbucket to get PR info
	var client *bitbucket.Client
	if cfg.Bitbucket.BaseURL != "" && config.GetToken() != "" {
		client, err = bitbucket.NewClient(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  Could not connect to Bitbucket: %v\n", err)
			fmt.Fprintf(os.Stderr, "   Showing local stack only\n\n")
		}
	}

	// Lookup PRs for each entry with a bookmark
	if client != nil {
		for i := range s.Entries {
			if s.Entries[i].Bookmark == "" {
				continue
			}
			pr, err := client.FindPRByBranch(s.Entries[i].Bookmark)
			if err != nil {
				continue
			}
			if pr != nil {
				s.Entries[i].PRNumber = pr.ID
				s.Entries[i].PRURL = pr.URL
				s.Entries[i].PRStatus = stack.Status(pr.State)
			}
		}
	}

	// Display
	fmt.Printf("Stack: %d commits on top of %s\n\n", len(s.Entries), s.Trunk)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "#\tChange\tBranch\tPR\tStatus")
	fmt.Fprintln(w, "-\t------\t------\t--\t------")

	for i, entry := range s.Entries {
		prInfo := "-"
		if entry.PRNumber > 0 {
			prInfo = fmt.Sprintf("#%d", entry.PRNumber)
		}

		status := formatStatusShort(entry.PRStatus)

		bookmark := entry.Bookmark
		if bookmark == "" {
			bookmark = "(no bookmark)"
		}

		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n",
			i+1,
			entry.ChangeID,
			bookmark,
			prInfo,
			status,
		)
	}
	w.Flush()

	// Show missing bookmarks warning
	missing := s.EntriesWithoutBookmarks()
	if len(missing) > 0 {
		fmt.Printf("\n⚠️  %d commit(s) without bookmarks. Run 'jj stack push' to create them.\n", len(missing))
	}

	return nil
}

func formatStatusShort(status stack.Status) string {
	switch status {
	case stack.StatusMerged:
		return "✅ Merged"
	case stack.StatusOpen:
		return "🟡 Open"
	case stack.StatusDraft:
		return "🔵 Draft"
	case stack.StatusDeclined:
		return "❌ Declined"
	default:
		return "-"
	}
}
