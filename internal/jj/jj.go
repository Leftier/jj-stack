package jj

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Commit represents a jj commit in the log
type Commit struct {
	ChangeID    string   `json:"change_id"`
	CommitID    string   `json:"commit_id"`
	Description string   `json:"description"`
	Bookmarks   []string `json:"bookmarks"`
	Empty       bool     `json:"empty"`
	Immutable   bool     `json:"immutable"`
}

// runJJ executes a jj command and returns stdout
func runJJ(args ...string) (string, error) {
	cmd := exec.Command("jj", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("jj %s failed: %s\n%s", strings.Join(args, " "), err, stderr.String())
	}

	return stdout.String(), nil
}

// GetLog returns the list of commits between @ and trunk
func GetLog(trunk string) ([]Commit, error) {
	// Use jj log with a simpler template that avoids JSON issues
	// We'll parse the output differently to avoid template escaping issues
	
	// Try multiple revset formats:
	// 1. trunk as bookmark: @:: ~ trunk::
	// 2. trunk as remote tracking: @:: ~ trunk@origin::
	// 3. Fallback: just show mutable ancestors: @:: & mutable()
	
	var output string
	var err error
	
	// First try with the trunk as-is
	revset := fmt.Sprintf("ancestors(@, 100) ~ ancestors(%s, 100)", trunk)
	output, err = runJJ("log", "--no-graph", "-r", revset, "-T", 
		`change_id.short() ++ "|||" ++ commit_id.short() ++ "|||" ++ description.first_line() ++ "|||" ++ bookmarks.join(",") ++ "|||" ++ empty ++ "|||" ++ immutable ++ "\n"`)
	
	// If that fails, try with remote tracking branch
	if err != nil {
		revset = fmt.Sprintf("ancestors(@, 100) ~ ancestors(%s@origin, 100)", trunk)
		output, err = runJJ("log", "--no-graph", "-r", revset, "-T", 
			`change_id.short() ++ "|||" ++ commit_id.short() ++ "|||" ++ description.first_line() ++ "|||" ++ bookmarks.join(",") ++ "|||" ++ empty ++ "|||" ++ immutable ++ "\n"`)
	}
	
	// If that still fails, just get mutable commits
	if err != nil {
		revset = "@ | ancestors(@) & mutable()"
		output, err = runJJ("log", "--no-graph", "-r", revset, "-T", 
			`change_id.short() ++ "|||" ++ commit_id.short() ++ "|||" ++ description.first_line() ++ "|||" ++ bookmarks.join(",") ++ "|||" ++ empty ++ "|||" ++ immutable ++ "\n"`)
	}
	
	if err != nil {
		return nil, err
	}

	var commits []Commit
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if line == "" {
			continue
		}
		
		// Parse pipe-separated format: change_id|||commit_id|||description|||bookmarks|||empty|||immutable
		parts := strings.Split(line, "|||")
		if len(parts) < 6 {
			continue
		}
		
		c := Commit{
			ChangeID:    strings.TrimSpace(parts[0]),
			CommitID:    strings.TrimSpace(parts[1]),
			Description: strings.TrimSpace(parts[2]),
			Empty:       strings.TrimSpace(parts[4]) == "true",
			Immutable:   strings.TrimSpace(parts[5]) == "true",
		}
		
		// Parse bookmarks (comma-separated)
		if bookmarkStr := strings.TrimSpace(parts[3]); bookmarkStr != "" {
			c.Bookmarks = strings.Split(bookmarkStr, ",")
		}
		
		// Skip empty and immutable commits
		if c.Empty || c.Immutable {
			continue
		}
		commits = append(commits, c)
	}

	// Reverse to get root→tip order
	for i, j := 0, len(commits)-1; i < j; i, j = i+1, j-1 {
		commits[i], commits[j] = commits[j], commits[i]
	}

	return commits, nil
}

// GetBookmarks returns all bookmarks
func GetBookmarks() (map[string]string, error) {
	output, err := runJJ("bookmark", "list", "--all")
	if err != nil {
		return nil, err
	}

	bookmarks := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Parse bookmark output: "name: change_id commit_id"
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			name := strings.TrimSpace(parts[0])
			// Extract change ID from the rest
			rest := strings.Fields(strings.TrimSpace(parts[1]))
			if len(rest) > 0 {
				bookmarks[name] = rest[0]
			}
		}
	}

	return bookmarks, nil
}

// CreateBookmark creates a new bookmark at the given change
func CreateBookmark(name, changeID string) error {
	_, err := runJJ("bookmark", "create", name, "-r", changeID)
	return err
}

// GitPush pushes all bookmarks to the remote
func GitPush() error {
	_, err := runJJ("git", "push", "--all")
	return err
}

// GitFetch fetches from the remote
func GitFetch() error {
	_, err := runJJ("git", "fetch")
	return err
}

// Rebase rebases the current stack onto the given destination
func Rebase(dest string) error {
	_, err := runJJ("rebase", "-d", dest)
	return err
}

// GetCurrentChangeID returns the change ID of the current working copy
func GetCurrentChangeID() (string, error) {
	output, err := runJJ("log", "-r", "@", "--no-graph", "-T", "change_id.short()")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}
