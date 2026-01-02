package stack

import (
	"github.com/leftier/jj-stack/internal/jj"
)

// Status represents the state of a PR
type Status string

const (
	StatusNone     Status = ""
	StatusOpen     Status = "OPEN"
	StatusMerged   Status = "MERGED"
	StatusDeclined Status = "DECLINED"
	StatusDraft    Status = "DRAFT"
)

// StackEntry represents a single commit in the stack with its PR info
type StackEntry struct {
	ChangeID    string
	CommitID    string
	Description string
	Bookmark    string

	// PR info (populated by Bitbucket lookup)
	PRNumber int
	PRStatus Status
	PRURL    string
}

// Stack represents the full stack of commits
type Stack struct {
	Entries []StackEntry
	Trunk   string
}

// DetectStack builds a Stack from jj log output
func DetectStack(trunk string) (*Stack, error) {
	commits, err := jj.GetLog(trunk)
	if err != nil {
		return nil, err
	}

	stack := &Stack{
		Trunk:   trunk,
		Entries: make([]StackEntry, 0, len(commits)),
	}

	for _, c := range commits {
		entry := StackEntry{
			ChangeID:    c.ChangeID,
			CommitID:    c.CommitID,
			Description: c.Description,
		}

		// Get first bookmark if any
		if len(c.Bookmarks) > 0 {
			entry.Bookmark = c.Bookmarks[0]
		}

		stack.Entries = append(stack.Entries, entry)
	}

	return stack, nil
}

// GetBaseRef returns the base branch for a given position in the stack
// Position 0 targets trunk, others target the previous entry's bookmark
func (s *Stack) GetBaseRef(position int) string {
	if position == 0 {
		return s.Trunk
	}
	return s.Entries[position-1].Bookmark
}

// FindByChangeID finds an entry by its change ID
func (s *Stack) FindByChangeID(changeID string) *StackEntry {
	for i := range s.Entries {
		if s.Entries[i].ChangeID == changeID {
			return &s.Entries[i]
		}
	}
	return nil
}

// EntriesWithBookmarks returns entries that have bookmarks
func (s *Stack) EntriesWithBookmarks() []StackEntry {
	var result []StackEntry
	for _, e := range s.Entries {
		if e.Bookmark != "" {
			result = append(result, e)
		}
	}
	return result
}

// EntriesWithoutBookmarks returns entries that lack bookmarks
func (s *Stack) EntriesWithoutBookmarks() []StackEntry {
	var result []StackEntry
	for _, e := range s.Entries {
		if e.Bookmark == "" {
			result = append(result, e)
		}
	}
	return result
}
