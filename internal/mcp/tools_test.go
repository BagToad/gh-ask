package mcp

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bagtoad/gh-ask/internal/comm"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockCommFactory(m *comm.MockCommunicator) func() (comm.Communicator, error) {
	return func() (comm.Communicator, error) { return m, nil }
}

func TestAskUser_Success(t *testing.T) {
	mock := &comm.MockCommunicator{
		CreateIssueFunc: func(_ context.Context, title, body string) (*comm.Issue, error) {
			return &comm.Issue{Number: 1, Title: title}, nil
		},
		PostCommentFunc: func(_ context.Context, issueNum int, body string) (int64, error) {
			return 100, nil
		},
		WaitForReplyFunc: func(_ context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
			return "yes", nil
		},
	}

	handler := makeAskUser(mockCommFactory(mock), nil)
	result, _, err := handler(context.Background(), nil, askUserInput{
		Question: "Do you approve?",
		Timeout:  "30m",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.IsError)

	text := extractText(t, result)
	assert.Contains(t, text, "yes")
}

func TestAskUser_Timeout(t *testing.T) {
	mock := &comm.MockCommunicator{
		CreateIssueFunc: func(_ context.Context, title, body string) (*comm.Issue, error) {
			return &comm.Issue{Number: 1, Title: title}, nil
		},
		PostCommentFunc: func(_ context.Context, issueNum int, body string) (int64, error) {
			return 100, nil
		},
		WaitForReplyFunc: func(_ context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
			return "", fmt.Errorf("timed out after %v", timeout)
		},
	}

	handler := makeAskUser(mockCommFactory(mock), nil)
	result, _, err := handler(context.Background(), nil, askUserInput{
		Question: "Are you there?",
		Timeout:  "1s",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.IsError)

	text := extractText(t, result)
	assert.Contains(t, text, "timeout")
}

func TestNotifyUser_Success(t *testing.T) {
	mock := &comm.MockCommunicator{
		CreateIssueFunc: func(_ context.Context, title, body string) (*comm.Issue, error) {
			return &comm.Issue{Number: 2, Title: title}, nil
		},
		PostCommentFunc: func(_ context.Context, issueNum int, body string) (int64, error) {
			return 200, nil
		},
	}

	handler := makeNotifyUser(mockCommFactory(mock))
	result, _, err := handler(context.Background(), nil, notifyUserInput{
		Message: "Build completed successfully",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.IsError)

	text := extractText(t, result)
	assert.Contains(t, text, "Notification posted")
	assert.Contains(t, text, "#2")
}

func TestListConversations_Success(t *testing.T) {
	mock := &comm.MockCommunicator{
		ListOpenIssuesFunc: func(_ context.Context) ([]comm.Issue, error) {
			return []comm.Issue{
				{Number: 10, Title: "Question about deployment", URL: "https://github.com/org/repo/issues/10"},
				{Number: 11, Title: "Review needed", URL: "https://github.com/org/repo/issues/11"},
			}, nil
		},
	}

	handler := makeListConversations(mockCommFactory(mock))
	result, _, err := handler(context.Background(), nil, listConversationsInput{})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.IsError)

	text := extractText(t, result)
	assert.Contains(t, text, "#10")
	assert.Contains(t, text, "#11")
	assert.Contains(t, text, "Question about deployment")
	assert.Contains(t, text, "Review needed")
}

// extractText pulls the concatenated text content from a CallToolResult.
func extractText(t *testing.T, result *sdkmcp.CallToolResult) string {
	t.Helper()
	var parts []string
	for _, c := range result.Content {
		if tc, ok := c.(*sdkmcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}
