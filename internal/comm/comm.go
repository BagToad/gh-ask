package comm

import (
	"context"
	"time"
)

// Issue represents a GitHub issue used as a conversation thread.
type Issue struct {
	Number       int
	Title        string
	State        string
	LastActivity time.Time
	URL          string
}

// Communicator abstracts all GitHub Issues communication operations.
type Communicator interface {
	CreateIssue(ctx context.Context, title, body string) (*Issue, error)
	PostComment(ctx context.Context, issueNum int, body string) (int64, error)
	WaitForReply(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error)
	ListOpenIssues(ctx context.Context) ([]Issue, error)
	CloseIssue(ctx context.Context, issueNum int) error
}
