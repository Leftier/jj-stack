package comment

import (
	"fmt"
	"strings"

	"github.com/leftier/jj-stack/internal/stack"
)

// GenerateStackComment creates the markdown comment for PR stack status
func GenerateStackComment(s *stack.Stack, currentPosition int) string {
	var sb strings.Builder

	sb.WriteString("<!-- jj-stack -->\n")
	sb.WriteString("## 📚 Stack Status\n\n")
	sb.WriteString("| # | PR | Status | Branch |\n")
	sb.WriteString("|---|-----|--------|--------|\n")

	// Track if any parent is not merged
	var blockedBy *stack.StackEntry
	
	for i, entry := range s.Entries {
		position := i + 1
		
		// Format PR link
		prLink := "-"
		if entry.PRNumber > 0 {
			prLink = fmt.Sprintf("[#%d](%s)", entry.PRNumber, entry.PRURL)
		}

		// Format status
		status := formatStatus(entry.PRStatus)

		// Format branch
		branch := fmt.Sprintf("`%s`", entry.Bookmark)
		if entry.Bookmark == "" {
			branch = "_no bookmark_"
		}

		// Format row
		if i == currentPosition {
			// Highlight current position
			sb.WriteString(fmt.Sprintf("| **%d** | **%s** | %s | %s |\n", 
				position, prLink, status, branch))
		} else {
			sb.WriteString(fmt.Sprintf("| %d | %s | %s | %s |\n", 
				position, prLink, status, branch))
		}

		// Check for blocker
		if i < currentPosition && entry.PRStatus != stack.StatusMerged {
			blockedBy = &entry
		}
	}

	// Add position indicator
	if currentPosition >= 0 && currentPosition < len(s.Entries) {
		sb.WriteString(fmt.Sprintf("\n> **← You are here** (PR %d of %d)\n", 
			currentPosition+1, len(s.Entries)))
	}

	// Add merge warning if blocked
	if blockedBy != nil && blockedBy.PRNumber > 0 {
		sb.WriteString(fmt.Sprintf("\n> ⚠️ **Do not merge** — Waiting on PR #%d to be merged first\n", 
			blockedBy.PRNumber))
	}

	sb.WriteString("\n---\n")
	sb.WriteString("_Updated by [jj-stack](https://github.com/leftier/jj-stack)_\n")

	return sb.String()
}

func formatStatus(status stack.Status) string {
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
		return "⚪ Not created"
	}
}
