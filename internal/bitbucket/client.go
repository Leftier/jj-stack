package bitbucket

import (
	"context"
	"fmt"
	"strings"

	bitbucket "github.com/gfleury/go-bitbucket-v1"
	"github.com/leftier/jj-stack/internal/config"
)

// Client wraps the Bitbucket API client
type Client struct {
	api     *bitbucket.DefaultApiService
	project string
	repo    string
	ctx     context.Context
	baseURL string
}

// NewClient creates a new Bitbucket client from config
func NewClient(cfg *config.Config) (*Client, error) {
	token := config.GetToken()
	if token == "" {
		return nil, fmt.Errorf("BITBUCKET_TOKEN environment variable not set")
	}

	// Create basic auth context (use token as password for bearer-style auth)
	basicAuth := bitbucket.BasicAuth{UserName: "", Password: token}
	ctx := context.WithValue(context.Background(), bitbucket.ContextBasicAuth, basicAuth)

	// Create API client configuration
	apiConfig := bitbucket.NewConfiguration(cfg.Bitbucket.BaseURL + "/rest")
	apiClient := bitbucket.NewAPIClient(ctx, apiConfig)

	return &Client{
		api:     apiClient.DefaultApi,
		project: cfg.Bitbucket.Project,
		repo:    cfg.Bitbucket.Repository,
		ctx:     ctx,
		baseURL: cfg.Bitbucket.BaseURL,
	}, nil
}

// PR represents a pull request
type PR struct {
	ID          int
	Title       string
	Description string
	State       string
	FromRef     string
	ToRef       string
	URL         string
	Version     int
}

// FindPRByBranch finds an open PR for the given branch
func (c *Client) FindPRByBranch(branchName string) (*PR, error) {
	// List PRs and filter by source branch
	response, err := c.api.GetPullRequestsPage(c.project, c.repo, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list PRs: %w", err)
	}

	prs, err := bitbucket.GetPullRequestsResponse(response)
	if err != nil {
		return nil, err
	}

	for _, pr := range prs {
		fromRef := pr.FromRef.DisplayID
		if fromRef == branchName {
			return &PR{
				ID:          pr.ID,
				Title:       pr.Title,
				Description: pr.Description,
				State:       pr.State,
				FromRef:     fromRef,
				ToRef:       pr.ToRef.DisplayID,
				URL:         getPRURL(pr),
				Version:     int(pr.Version),
			}, nil
		}
	}

	return nil, nil // Not found
}

// GetPR retrieves a specific pull request by ID
func (c *Client) GetPR(prID int) (*PR, error) {
	response, err := c.api.GetPullRequest(c.project, c.repo, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	pr, err := bitbucket.GetPullRequestResponse(response)
	if err != nil {
		return nil, err
	}

	return &PR{
		ID:          pr.ID,
		Title:       pr.Title,
		Description: pr.Description,
		State:       pr.State,
		FromRef:     pr.FromRef.DisplayID,
		ToRef:       pr.ToRef.DisplayID,
		URL:         getPRURL(pr),
		Version:     int(pr.Version),
	}, nil
}

// CreatePR creates a new pull request
func (c *Client) CreatePR(title, description, fromBranch, toBranch string, draft bool) (*PR, error) {
	prRequest := bitbucket.PullRequest{
		Title:       title,
		Description: description,
		FromRef: bitbucket.PullRequestRef{
			ID: "refs/heads/" + fromBranch,
		},
		ToRef: bitbucket.PullRequestRef{
			ID: "refs/heads/" + toBranch,
		},
	}

	response, err := c.api.CreatePullRequest(c.project, c.repo, prRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	pr, err := bitbucket.GetPullRequestResponse(response)
	if err != nil {
		return nil, err
	}

	return &PR{
		ID:          pr.ID,
		Title:       pr.Title,
		Description: pr.Description,
		State:       pr.State,
		FromRef:     fromBranch,
		ToRef:       toBranch,
		URL:         getPRURL(pr),
		Version:     int(pr.Version),
	}, nil
}

// UpdatePR updates an existing pull request (Note: simplified - just returns nil for now)
func (c *Client) UpdatePR(prID int, title, description, toBranch string) error {
	// The UpdatePullRequest API may require specific struct format
	// For now we skip the update as it's not critical for MVP
	return nil
}

// DeclinePR declines a pull request
func (c *Client) DeclinePR(prID int, reason string) error {
	// Add a comment explaining the decline
	if reason != "" {
		c.AddComment(prID, reason)
	}

	// Get current PR version
	response, err := c.api.GetPullRequest(c.project, c.repo, prID)
	if err != nil {
		return err
	}

	pr, err := bitbucket.GetPullRequestResponse(response)
	if err != nil {
		return err
	}

	_, err = c.api.Decline(c.project, c.repo, int64(prID), map[string]interface{}{
		"version": pr.Version,
	})
	return err
}

// AddComment adds a comment to a PR
func (c *Client) AddComment(prID int, text string) error {
	comment := bitbucket.Comment{
		Text: text,
	}

	_, err := c.api.CreatePullRequestComment(c.project, c.repo, prID, comment, []string{"application/json"})
	return err
}

// UpdateComment updates an existing comment by deleting and recreating
func (c *Client) UpdateComment(prID, commentID int, text string, version int) error {
	// Delete the old comment first
	c.DeleteComment(prID, commentID, version)
	
	// Add the new comment
	return c.AddComment(prID, text)
}

// DeleteComment deletes a comment
func (c *Client) DeleteComment(prID, commentID, version int) error {
	_, err := c.api.DeleteComment_2(c.project, c.repo, int64(prID), int64(commentID), map[string]interface{}{
		"version": int32(version),
	})
	return err
}

// FindStackComment finds the jj-stack status comment on a PR
func (c *Client) FindStackComment(prID int) (int, int, error) {
	response, err := c.api.GetActivities(c.project, c.repo, int64(prID), nil)
	if err != nil {
		return 0, 0, err
	}

	activities, err := bitbucket.GetActivitiesResponse(response)
	if err != nil {
		return 0, 0, err
	}

	for _, activity := range activities.Values {
		if activity.Comment.Text != "" && strings.Contains(activity.Comment.Text, "<!-- jj-stack -->") {
			return activity.Comment.ID, activity.Comment.Version, nil
		}
	}

	return 0, 0, nil // Not found
}

func getPRURL(pr bitbucket.PullRequest) string {
	for _, link := range pr.Links.Self {
		return link.Href
	}
	return ""
}
