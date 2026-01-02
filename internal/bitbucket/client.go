package bitbucket

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	bitbucket "github.com/gfleury/go-bitbucket-v1"
	"github.com/user/jj-stack/internal/config"
)

// Client wraps the Bitbucket API client
type Client struct {
	api     *bitbucket.DefaultApiService
	project string
	repo    string
	ctx     context.Context
}

// NewClient creates a new Bitbucket client from config
func NewClient(cfg *config.Config) (*Client, error) {
	token := config.GetToken()
	if token == "" {
		return nil, fmt.Errorf("BITBUCKET_TOKEN environment variable not set")
	}

	// Create HTTP client with bearer token auth
	httpClient := &http.Client{}

	// Configure the API client
	apiConfig := bitbucket.NewConfiguration(cfg.Bitbucket.BaseURL + "/rest")
	apiConfig.HTTPClient = httpClient
	apiConfig.AddDefaultHeader("Authorization", "Bearer "+token)

	apiClient := bitbucket.NewAPIClient(apiConfig)

	return &Client{
		api:     apiClient.DefaultApi,
		project: cfg.Bitbucket.Project,
		repo:    cfg.Bitbucket.Repository,
		ctx:     context.Background(),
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
}

// FindPRByBranch finds an open PR for the given branch
func (c *Client) FindPRByBranch(branchName string) (*PR, error) {
	// List PRs and filter by source branch
	response, err := c.api.GetPullRequests(c.project, c.repo, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list PRs: %w", err)
	}

	prs, err := bitbucket.GetPullRequestsResponse(response)
	if err != nil {
		return nil, err
	}

	for _, pr := range prs {
		fromRef := pr.FromRef.DisplayId
		if fromRef == branchName {
			return &PR{
				ID:          pr.ID,
				Title:       pr.Title,
				Description: pr.Description,
				State:       pr.State,
				FromRef:     fromRef,
				ToRef:       pr.ToRef.DisplayId,
				URL:         getPRURL(pr),
			}, nil
		}
	}

	return nil, nil // Not found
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

	// Note: Bitbucket DC draft PRs may require different handling
	// depending on version - some use state, others use draft field

	response, err := c.api.CreatePullRequest(c.project, c.repo, prRequest, nil)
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
	}, nil
}

// UpdatePR updates an existing pull request
func (c *Client) UpdatePR(prID int, title, description, toBranch string) error {
	pr := bitbucket.PullRequest{
		ID:          prID,
		Title:       title,
		Description: description,
		ToRef: bitbucket.PullRequestRef{
			ID: "refs/heads/" + toBranch,
		},
		Version: 0, // Will be fetched
	}

	// Get current version
	response, err := c.api.GetPullRequest(c.project, c.repo, prID)
	if err != nil {
		return fmt.Errorf("failed to get PR: %w", err)
	}

	currentPR, err := bitbucket.GetPullRequestResponse(response)
	if err != nil {
		return err
	}
	pr.Version = currentPR.Version

	_, err = c.api.UpdatePullRequest(c.project, c.repo, prID, pr)
	return err
}

// DeclinePR declines a pull request
func (c *Client) DeclinePR(prID int, reason string) error {
	// Get current version
	response, err := c.api.GetPullRequest(c.project, c.repo, prID)
	if err != nil {
		return err
	}

	pr, err := bitbucket.GetPullRequestResponse(response)
	if err != nil {
		return err
	}

	// Add a comment explaining the decline
	if reason != "" {
		c.AddComment(prID, reason)
	}

	_, err = c.api.DeclinePullRequest(c.project, c.repo, prID, pr.Version, nil)
	return err
}

// AddComment adds a comment to a PR
func (c *Client) AddComment(prID int, text string) error {
	comment := bitbucket.Comment{
		Text: text,
	}

	_, err := c.api.CreatePullRequestComment(c.project, c.repo, prID, comment, nil)
	return err
}

// UpdateComment updates an existing comment
func (c *Client) UpdateComment(prID, commentID int, text string, version int) error {
	comment := bitbucket.Comment{
		Text:    text,
		Version: version,
	}

	_, err := c.api.UpdatePullRequestComment(c.project, c.repo, prID, commentID, comment)
	return err
}

// DeleteComment deletes a comment
func (c *Client) DeleteComment(prID, commentID, version int) error {
	_, err := c.api.DeletePullRequestComment(c.project, c.repo, prID, commentID, nil)
	return err
}

// FindStackComment finds the jj-stack status comment on a PR
func (c *Client) FindStackComment(prID int) (int, int, error) {
	response, err := c.api.GetPullRequestComments(c.project, c.repo, prID, nil)
	if err != nil {
		return 0, 0, err
	}

	comments, err := bitbucket.GetCommentsResponse(response)
	if err != nil {
		return 0, 0, err
	}

	for _, comment := range comments {
		if strings.Contains(comment.Text, "<!-- jj-stack -->") {
			return int(comment.ID), int(comment.Version), nil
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
