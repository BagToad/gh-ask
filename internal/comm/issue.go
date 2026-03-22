package comm

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/go-github/v72/github"
)

const defaultMarker = "<!-- gh-ask-agent -->"
const defaultAPIBase = "https://api.github.com"

// Identity determines how agent comments are distinguished from user comments.
type Identity struct {
	Mode     string // "marker" or "bot"
	BotLogin string // only set in bot mode
	Mention  string // username to @mention (only in bot mode)
	Marker   string // HTML comment marker, default "<!-- gh-ask-agent -->"
}

// GitHubComm implements Communicator using the GitHub Issues API.
type GitHubComm struct {
	client       *github.Client
	httpClient   *http.Client
	authToken    string // token used for issues/comments (bot token in bot mode)
	webhookToken string // token used for webhook management (always the repo owner's token)
	apiBase      string
	owner        string
	repo         string
	identity     Identity
}

// NewGitHubComm creates a GitHubComm with the given HTTP client and repo details.
// webhookToken should be the repo owner's token (required for webhook admin).
// In marker mode, authToken and webhookToken are typically the same.
func NewGitHubComm(httpClient *http.Client, authToken, webhookToken, owner, repo string, identity Identity) *GitHubComm {
	if identity.Marker == "" {
		identity.Marker = defaultMarker
	}
	if webhookToken == "" {
		webhookToken = authToken
	}
	return &GitHubComm{
		client:       github.NewClient(httpClient),
		httpClient:   httpClient,
		authToken:    authToken,
		webhookToken: webhookToken,
		apiBase:      defaultAPIBase,
		owner:        owner,
		repo:         repo,
		identity:     identity,
	}
}

// SplitRepo splits an "owner/repo" string into owner and repo parts.
func SplitRepo(nwo string) (string, string, error) {
	parts := strings.SplitN(nwo, "/", 3)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repo format %q: expected owner/repo", nwo)
	}
	return parts[0], parts[1], nil
}

func (g *GitHubComm) CreateIssue(ctx context.Context, title, body string) (*Issue, error) {
	req := &github.IssueRequest{
		Title:  github.String(title),
		Body:   github.String(body),
		Labels: &[]string{"gh-ask"},
	}
	issue, _, err := g.client.Issues.Create(ctx, g.owner, g.repo, req)
	if err != nil {
		return nil, fmt.Errorf("creating issue: %w", err)
	}
	return ghIssueToIssue(issue), nil
}

func (g *GitHubComm) PostComment(ctx context.Context, issueNum int, body string) (int64, error) {
	body = g.prepareCommentBody(body)
	comment := &github.IssueComment{
		Body: github.String(body),
	}
	created, _, err := g.client.Issues.CreateComment(ctx, g.owner, g.repo, issueNum, comment)
	if err != nil {
		return 0, fmt.Errorf("posting comment on issue #%d: %w", issueNum, err)
	}
	return created.GetID(), nil
}

func (g *GitHubComm) ListOpenIssues(ctx context.Context) ([]Issue, error) {
	opts := &github.IssueListByRepoOptions{
		Labels: []string{"gh-ask"},
		State:  "open",
	}
	ghIssues, _, err := g.client.Issues.ListByRepo(ctx, g.owner, g.repo, opts)
	if err != nil {
		return nil, fmt.Errorf("listing open issues: %w", err)
	}
	issues := make([]Issue, 0, len(ghIssues))
	for _, gi := range ghIssues {
		issues = append(issues, *ghIssueToIssue(gi))
	}
	return issues, nil
}

func (g *GitHubComm) CloseIssue(ctx context.Context, issueNum int) error {
	req := &github.IssueRequest{
		State: github.String("closed"),
	}
	_, _, err := g.client.Issues.Edit(ctx, g.owner, g.repo, issueNum, req)
	if err != nil {
		return fmt.Errorf("closing issue #%d: %w", issueNum, err)
	}
	return nil
}

func (g *GitHubComm) WaitForReply(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
	return waitForReplyViaWebhook(ctx, g.httpClient, g.apiBase, g.owner, g.repo, g.webhookToken, issueNum, afterCommentID, g.identity, timeout)
}

func (g *GitHubComm) prepareCommentBody(body string) string {
	switch g.identity.Mode {
	case "marker":
		return g.identity.Marker + "\n" + body
	case "bot":
		if g.identity.Mention != "" {
			return "@" + g.identity.Mention + " " + body
		}
		return body
	default:
		return body
	}
}

func ghIssueToIssue(gi *github.Issue) *Issue {
	return &Issue{
		Number:       gi.GetNumber(),
		Title:        gi.GetTitle(),
		State:        gi.GetState(),
		LastActivity: gi.GetUpdatedAt().Time,
		URL:          gi.GetHTMLURL(),
	}
}
