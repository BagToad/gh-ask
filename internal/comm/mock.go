package comm

import (
	"context"
	"time"
)

// MockCommunicator implements Communicator with configurable function fields.
type MockCommunicator struct {
	CreateIssueFunc    func(ctx context.Context, title, body string) (*Issue, error)
	PostCommentFunc    func(ctx context.Context, issueNum int, body string) (int64, error)
	WaitForReplyFunc   func(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error)
	ListOpenIssuesFunc func(ctx context.Context) ([]Issue, error)
	CloseIssueFunc     func(ctx context.Context, issueNum int) error
}

func (m *MockCommunicator) CreateIssue(ctx context.Context, title, body string) (*Issue, error) {
	if m.CreateIssueFunc != nil {
		return m.CreateIssueFunc(ctx, title, body)
	}
	return nil, nil
}

func (m *MockCommunicator) PostComment(ctx context.Context, issueNum int, body string) (int64, error) {
	if m.PostCommentFunc != nil {
		return m.PostCommentFunc(ctx, issueNum, body)
	}
	return 0, nil
}

func (m *MockCommunicator) WaitForReply(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
	if m.WaitForReplyFunc != nil {
		return m.WaitForReplyFunc(ctx, issueNum, afterCommentID, timeout)
	}
	return "", nil
}

func (m *MockCommunicator) ListOpenIssues(ctx context.Context) ([]Issue, error) {
	if m.ListOpenIssuesFunc != nil {
		return m.ListOpenIssuesFunc(ctx)
	}
	return nil, nil
}

func (m *MockCommunicator) CloseIssue(ctx context.Context, issueNum int) error {
	if m.CloseIssueFunc != nil {
		return m.CloseIssueFunc(ctx, issueNum)
	}
	return nil
}
