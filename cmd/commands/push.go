package commands

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/leftier/jj-stack/internal/bitbucket"
	"github.com/leftier/jj-stack/internal/comment"
	"github.com/leftier/jj-stack/internal/config"
	"github.com/leftier/jj-stack/internal/jj"
	"github.com/leftier/jj-stack/internal/stack"
)

var (
	pushLimit  int
	pushDryRun bool
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push the stack and create/update PRs",
	Long: `Pushes all bookmarks to the remote and creates or updates pull requests
for each commit in the stack. The first PR targets trunk, subsequent PRs
target the previous PR's branch.`,
	RunE: runPush,
}

func init() {
	pushCmd.Flags().IntVarP(&pushLimit, "limit", "l", 5, "Maximum number of commits to push")
	pushCmd.Flags().BoolVarP(&pushDryRun, "dry-run", "n", false, "Show what would happen without making changes")
}

func runPush(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := config.Load(".jj-stack.toml")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return err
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

	// Limit stack size
	if len(s.Entries) > pushLimit {
		fmt.Printf("Stack has %d commits, limiting to %d (use --limit to change)\n", 
			len(s.Entries), pushLimit)
		s.Entries = s.Entries[:pushLimit]
	}

	// Check for missing bookmarks
	reader := bufio.NewReader(os.Stdin)
	for i := range s.Entries {
		if s.Entries[i].Bookmark == "" {
			fmt.Printf("\n📝 Commit %s needs a bookmark:\n", s.Entries[i].ChangeID)
			fmt.Printf("   %s\n", s.Entries[i].Description)
			fmt.Print("   Bookmark name (e.g., feature/PROJ-123_desc): ")
			
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			
			if name == "" {
				return fmt.Errorf("bookmark name is required")
			}

			if pushDryRun {
				fmt.Printf("   [dry-run] Would create bookmark: %s\n", name)
			} else {
				if err := jj.CreateBookmark(name, s.Entries[i].ChangeID); err != nil {
					return fmt.Errorf("failed to create bookmark: %w", err)
				}
				fmt.Printf("   ✅ Created bookmark: %s\n", name)
			}
			s.Entries[i].Bookmark = name
		}
	}

	// Push to remote
	fmt.Println("\n📤 Pushing branches...")
	if pushDryRun {
		fmt.Println("[dry-run] Would run: jj git push --all")
	} else {
		if err := jj.GitPush(); err != nil {
			return fmt.Errorf("failed to push: %w", err)
		}
		fmt.Println("✅ Pushed all branches")
	}

	// Connect to Bitbucket
	client, err := bitbucket.NewClient(cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to Bitbucket: %w", err)
	}

	// Create/update PRs
	fmt.Println("\n🔄 Syncing PRs...")
	for i := range s.Entries {
		entry := &s.Entries[i]
		if entry.Bookmark == "" {
			continue
		}

		baseRef := s.GetBaseRef(i)
		
		// Check if PR exists
		existingPR, err := client.FindPRByBranch(entry.Bookmark)
		if err != nil {
			fmt.Printf("⚠️  Failed to check PR for %s: %v\n", entry.Bookmark, err)
			continue
		}

		if existingPR != nil {
			// Update existing PR
			entry.PRNumber = existingPR.ID
			entry.PRURL = existingPR.URL
			entry.PRStatus = stack.Status(existingPR.State)

			// Check if base needs updating
			if existingPR.ToRef != baseRef {
				if pushDryRun {
					fmt.Printf("[dry-run] Would update PR #%d base: %s → %s\n", 
						existingPR.ID, existingPR.ToRef, baseRef)
				} else {
					if err := client.UpdatePR(existingPR.ID, existingPR.Title, existingPR.Description, baseRef); err != nil {
						fmt.Printf("⚠️  Failed to update PR #%d: %v\n", existingPR.ID, err)
					} else {
						fmt.Printf("✅ Updated PR #%d base → %s\n", existingPR.ID, baseRef)
					}
				}
			} else {
				fmt.Printf("✅ PR #%d exists for %s\n", existingPR.ID, entry.Bookmark)
			}
		} else {
			// Create new PR
			isDraft := i > 0 // First PR is open, rest are drafts

			title, description := promptForPR(entry.Description, reader)
			
			if pushDryRun {
				fmt.Printf("[dry-run] Would create PR: %s → %s\n", entry.Bookmark, baseRef)
				if isDraft {
					fmt.Println("           (as draft)")
				}
			} else {
				pr, err := client.CreatePR(title, description, entry.Bookmark, baseRef, isDraft)
				if err != nil {
					fmt.Printf("❌ Failed to create PR for %s: %v\n", entry.Bookmark, err)
					continue
				}
				entry.PRNumber = pr.ID
				entry.PRURL = pr.URL
				entry.PRStatus = stack.StatusOpen
				if isDraft {
					entry.PRStatus = stack.StatusDraft
				}
				fmt.Printf("✅ Created PR #%d: %s → %s\n", pr.ID, entry.Bookmark, baseRef)
			}
		}
	}

	// Update stack comments on all PRs
	fmt.Println("\n📝 Updating stack comments...")
	for i := range s.Entries {
		entry := &s.Entries[i]
		if entry.PRNumber == 0 {
			continue
		}

		commentText := comment.GenerateStackComment(s, i)

		if pushDryRun {
			fmt.Printf("[dry-run] Would update stack comment on PR #%d\n", entry.PRNumber)
		} else {
			// Find existing stack comment
			commentID, version, _ := client.FindStackComment(entry.PRNumber)

			if commentID > 0 {
				// Update existing
				if err := client.UpdateComment(entry.PRNumber, commentID, commentText, version); err != nil {
					fmt.Printf("⚠️  Failed to update comment on PR #%d: %v\n", entry.PRNumber, err)
				}
			} else {
				// Create new
				if err := client.AddComment(entry.PRNumber, commentText); err != nil {
					fmt.Printf("⚠️  Failed to add comment on PR #%d: %v\n", entry.PRNumber, err)
				}
			}
		}
	}

	fmt.Println("\n✅ Done!")
	return nil
}

func promptForPR(commitMessage string, reader *bufio.Reader) (string, string) {
	// Parse commit message
	lines := strings.SplitN(commitMessage, "\n", 2)
	title := lines[0]
	description := ""
	if len(lines) > 1 {
		description = strings.TrimSpace(lines[1])
	}

	fmt.Printf("\n📋 PR for: %s\n", title)
	fmt.Printf("   Title [%s]: ", title)
	
	newTitle, _ := reader.ReadString('\n')
	newTitle = strings.TrimSpace(newTitle)
	if newTitle != "" {
		title = newTitle
	}

	// Open editor for description
	if os.Getenv("EDITOR") != "" && description != "" {
		fmt.Print("   Open editor for description? [Y/n]: ")
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "n" && answer != "no" {
			edited, err := openEditor(description)
			if err == nil {
				description = edited
			}
		}
	}

	return title, description
}

func openEditor(content string) (string, error) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	// Create temp file
	tmpfile, err := os.CreateTemp("", "jj-stack-*.md")
	if err != nil {
		return content, err
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(content); err != nil {
		return content, err
	}
	tmpfile.Close()

	// Open editor
	cmd := exec.Command(editor, tmpfile.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return content, err
	}

	// Read result
	result, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return content, err
	}

	return string(result), nil
}
