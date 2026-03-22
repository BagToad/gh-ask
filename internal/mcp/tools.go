package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// --- input structs ---

type askUserInput struct {
	Question string `json:"question" jsonschema:"description=The question to ask the user,required"`
	IssueID  int    `json:"issue_id,omitempty" jsonschema:"description=Existing issue number to use as conversation thread"`
	Timeout  string `json:"timeout,omitempty" jsonschema:"description=How long to wait for a reply (e.g. 30m or 1h)"`
	Context  string `json:"context,omitempty" jsonschema:"description=Additional context to include in the comment"`
}

type notifyUserInput struct {
	Message string `json:"message" jsonschema:"description=The message to post,required"`
	IssueID int    `json:"issue_id,omitempty" jsonschema:"description=Existing issue number to use as conversation thread"`
}

type getReplyInput struct {
	IssueID        int `json:"issue_id" jsonschema:"description=Issue number to check for replies,required"`
	SinceCommentID int `json:"since_comment_id,omitempty" jsonschema:"description=Only look at comments after this comment ID"`
}

type listConversationsInput struct{}

// registerTools adds all gh-ask tools to the server.
func registerTools(srv *sdkmcp.Server, commFactory func() (comm.Communicator, error), cfgLoader func() (*config.Config, error)) {
	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "ask_user",
		Description: "Ask the user a question via a GitHub issue thread and wait for their reply",
	}, makeAskUser(commFactory, cfgLoader))

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "notify_user",
		Description: "Post a notification message to the user via a GitHub issue thread (fire-and-forget)",
	}, makeNotifyUser(commFactory))

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "get_reply",
		Description: "Non-blocking check for a new reply on a conversation thread",
	}, makeGetReply(commFactory))

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "list_conversations",
		Description: "List all open conversation threads",
	}, makeListConversations(commFactory))
}

// --- tool handlers ---

func makeAskUser(commFactory func() (comm.Communicator, error), cfgLoader func() (*config.Config, error)) sdkmcp.ToolHandlerFor[askUserInput, any] {
	return func(ctx context.Context, req *sdkmcp.CallToolRequest, in askUserInput) (*sdkmcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Question) == "" {
			return errResult("question must not be empty"), nil, nil
		}

		c, err := commFactory()
		if err != nil {
			return errResult(fmt.Sprintf("failed to create communicator: %v", err)), nil, nil
		}

		issueNum := in.IssueID
		if issueNum == 0 {
			title := truncate(in.Question, 80)
			body := in.Question
			if in.Context != "" {
				body = fmt.Sprintf("%s\n\n---\n**Context:** %s", in.Question, in.Context)
			}
			issue, createErr := c.CreateIssue(ctx, title, body)
			if createErr != nil {
				return errResult(fmt.Sprintf("failed to create issue: %v", createErr)), nil, nil
			}
			if issue == nil {
				return errResult("failed to create issue: received nil issue"), nil, nil
			}
			issueNum = issue.Number
		}

		comment := in.Question
		if in.Context != "" {
			comment = fmt.Sprintf("%s\n\n---\n**Context:** %s", in.Question, in.Context)
		}
		commentID, postErr := c.PostComment(ctx, issueNum, comment)
		if postErr != nil {
			return errResult(fmt.Sprintf("failed to post comment: %v", postErr)), nil, nil
		}

		timeout := 1 * time.Hour
		if in.Timeout != "" {
			parsed, parseErr := time.ParseDuration(in.Timeout)
			if parseErr == nil {
				timeout = parsed
			}
		}
		if cfgLoader != nil {
			if cfg, cfgErr := cfgLoader(); cfgErr == nil && cfg.Timeout > 0 {
				// only override if user didn't specify an explicit timeout
				if in.Timeout == "" {
					timeout = cfg.Timeout
				}
			}
		}

		reply, waitErr := c.WaitForReply(ctx, issueNum, commentID, timeout)
		if waitErr != nil {
			return errResult(fmt.Sprintf("timeout waiting for reply on issue #%d: %v", issueNum, waitErr)), nil, nil
		}

		return textResult(reply), nil, nil
	}
}

func makeNotifyUser(commFactory func() (comm.Communicator, error)) sdkmcp.ToolHandlerFor[notifyUserInput, any] {
	return func(ctx context.Context, req *sdkmcp.CallToolRequest, in notifyUserInput) (*sdkmcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Message) == "" {
			return errResult("message must not be empty"), nil, nil
		}

		c, err := commFactory()
		if err != nil {
			return errResult(fmt.Sprintf("failed to create communicator: %v", err)), nil, nil
		}

		issueNum := in.IssueID
		if issueNum == 0 {
			title := truncate(in.Message, 80)
			issue, createErr := c.CreateIssue(ctx, title, in.Message)
			if createErr != nil {
				return errResult(fmt.Sprintf("failed to create issue: %v", createErr)), nil, nil
			}
			if issue == nil {
				return errResult("failed to create issue: received nil issue"), nil, nil
			}
			issueNum = issue.Number
		}

		_, postErr := c.PostComment(ctx, issueNum, in.Message)
		if postErr != nil {
			return errResult(fmt.Sprintf("failed to post comment: %v", postErr)), nil, nil
		}

		return textResult(fmt.Sprintf("Notification posted to issue #%d", issueNum)), nil, nil
	}
}

func makeGetReply(commFactory func() (comm.Communicator, error)) sdkmcp.ToolHandlerFor[getReplyInput, any] {
	return func(ctx context.Context, req *sdkmcp.CallToolRequest, in getReplyInput) (*sdkmcp.CallToolResult, any, error) {
		c, err := commFactory()
		if err != nil {
			return errResult(fmt.Sprintf("failed to create communicator: %v", err)), nil, nil
		}

		// Use WaitForReply with a very short timeout for a non-blocking check.
		reply, waitErr := c.WaitForReply(ctx, in.IssueID, int64(in.SinceCommentID), 1*time.Second)
		if waitErr != nil {
			return textResult(`{"replied": false, "reply": ""}`), nil, nil
		}

		return textResult(fmt.Sprintf(`{"replied": true, "reply": %q}`, reply)), nil, nil
	}
}

func makeListConversations(commFactory func() (comm.Communicator, error)) sdkmcp.ToolHandlerFor[listConversationsInput, any] {
	return func(ctx context.Context, req *sdkmcp.CallToolRequest, in listConversationsInput) (*sdkmcp.CallToolResult, any, error) {
		c, err := commFactory()
		if err != nil {
			return errResult(fmt.Sprintf("failed to create communicator: %v", err)), nil, nil
		}

		issues, listErr := c.ListOpenIssues(ctx)
		if listErr != nil {
			return errResult(fmt.Sprintf("failed to list issues: %v", listErr)), nil, nil
		}

		if len(issues) == 0 {
			return textResult("No open conversations."), nil, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Open conversations (%d):\n", len(issues)))
		for _, iss := range issues {
			sb.WriteString(fmt.Sprintf("- #%d: %s (%s)\n", iss.Number, iss.Title, iss.URL))
		}
		return textResult(sb.String()), nil, nil
	}
}

// --- helpers ---

func textResult(text string) *sdkmcp.CallToolResult {
	return &sdkmcp.CallToolResult{
		Content: []sdkmcp.Content{
			&sdkmcp.TextContent{Text: text},
		},
	}
}

func errResult(msg string) *sdkmcp.CallToolResult {
	return &sdkmcp.CallToolResult{
		Content: []sdkmcp.Content{
			&sdkmcp.TextContent{Text: msg},
		},
		IsError: true,
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
