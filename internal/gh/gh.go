package gh

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/go-github/v60/github"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

type Client struct {
	gh     *github.Client
	logger *zap.Logger
}

func New(token string) *Client {
	if token == "" {
		return &Client{
			logger: zap.NewNop(),
		}
	}

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	return &Client{
		gh:     github.NewClient(tc),
		logger: zap.NewNop(),
	}
}

// DeleteExistingComments deletes every PR comment that match accepts and returns
// how many it deleted. It reads all pages: the API returns 30 comments at a time.
func (c *Client) DeleteExistingComments(ctx context.Context, owner, repo string, prNumber int, match func(body string) bool) (int, error) {
	if c.gh == nil {
		return 0, fmt.Errorf("GitHub client not initialized - token may be missing")
	}

	// List everything before deleting: deleting while paging shifts later pages.
	var ids []int64
	opts := &github.IssueListCommentsOptions{ListOptions: github.ListOptions{PerPage: 100}}
	for {
		comments, resp, err := c.gh.Issues.ListComments(ctx, owner, repo, prNumber, opts)
		if err != nil {
			return 0, fmt.Errorf("failed to list comments: %w", err)
		}
		for _, comment := range comments {
			if match(comment.GetBody()) {
				ids = append(ids, comment.GetID())
			}
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	for i, id := range ids {
		if _, err := c.gh.Issues.DeleteComment(ctx, owner, repo, id); err != nil {
			return i, fmt.Errorf("failed to delete comment %d: %w", id, err)
		}
	}

	return len(ids), nil
}

func (c *Client) PostPRComment(ctx context.Context, owner, repo string, prNumber int, body string) error {
	if c.gh == nil {
		return fmt.Errorf("GitHub client not initialized - token may be missing")
	}

	comment := &github.IssueComment{Body: github.String(body)}
	_, _, err := c.gh.Issues.CreateComment(ctx, owner, repo, prNumber, comment)
	if err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}

	return nil
}

func (c *Client) ParseEvent(payload []byte) (Event, error) {
	var event Event

	err := json.Unmarshal(payload, &event)
	if err != nil {
		return event, fmt.Errorf("failed to parse event payload: %w", err)
	}

	return event, nil
}

// Event represents the structure of GitHub event payload
type Event struct {
	PullRequest PullRequest `json:"pull_request"`
	Repository  Repository  `json:"repository"`
}

type PullRequest struct {
	Number      int    `json:"number"`
	CommentsURL string `json:"comments_url"`
}

type Repository struct {
	Owner struct {
		Login string `json:"login"`
	} `json:"owner"`
	Name            string `json:"name"`
	IssueCommentURL string `json:"issue_comment_url"`
}
