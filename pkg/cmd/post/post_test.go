package post

import (
	"context"
	"testing"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostRun(t *testing.T) {
	tests := []struct {
		name       string
		opts       *PostOptions
		wantStderr string
		wantErr    string
	}{
		{
			name: "post creates issue and comments",
			opts: &PostOptions{
				Message: "deploy complete",
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "owner/repo"}, nil
				},
				Comm: &comm.MockCommunicator{
					CreateIssueFunc: func(ctx context.Context, title, body string) (*comm.Issue, error) {
						assert.Equal(t, "📢 Agent Notification", title)
						return &comm.Issue{Number: 7}, nil
					},
					PostCommentFunc: func(ctx context.Context, issueNum int, body string) (int64, error) {
						assert.Equal(t, 7, issueNum)
						assert.Equal(t, "deploy complete", body)
						return 50, nil
					},
				},
			},
			wantStderr: "✓ Notification posted on issue #7\n",
		},
		{
			name: "post to existing issue",
			opts: &PostOptions{
				Message: "heads up",
				IssueID: 3,
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "owner/repo"}, nil
				},
				Comm: &comm.MockCommunicator{
					CreateIssueFunc: func(ctx context.Context, title, body string) (*comm.Issue, error) {
						t.Fatal("CreateIssue should not be called")
						return nil, nil
					},
					PostCommentFunc: func(ctx context.Context, issueNum int, body string) (int64, error) {
						assert.Equal(t, 3, issueNum)
						return 60, nil
					},
				},
			},
			wantStderr: "✓ Notification posted on issue #3\n",
		},
		{
			name: "unconfigured repo",
			opts: &PostOptions{
				Message: "hello",
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: ""}, nil
				},
				Comm: &comm.MockCommunicator{},
			},
			wantErr: "repo not configured",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ios, _, _, stderr := iostreams.Test()
			tt.opts.IO = ios

			err := postRun(tt.opts)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				var cfgErr *cmdutil.ConfigError
				assert.ErrorAs(t, err, &cfgErr)
				return
			}

			require.NoError(t, err)
			if tt.wantStderr != "" {
				assert.Equal(t, tt.wantStderr, stderr.String())
			}
		})
	}
}

func TestNewCmdPost_Args(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
		wantMsg string
		wantI   int
	}{
		{
			name:    "basic message",
			args:    []string{"done"},
			wantMsg: "done",
		},
		{
			name:    "with issue flag",
			args:    []string{"--issue", "3", "hello"},
			wantMsg: "hello",
			wantI:   3,
		},
		{
			name:    "missing message argument",
			args:    []string{},
			wantErr: "accepts 1 arg(s), received 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var captured *PostOptions
			f := &cmdutil.Factory{
				IOStreams: func() *iostreams.IOStreams { ios, _, _, _ := iostreams.Test(); return ios }(),
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "o/r"}, nil
				},
			}

			cmd := NewCmdPost(f, func(opts *PostOptions) error {
				captured = opts
				return nil
			})
			cmd.SetArgs(tt.args)
			cmd.SetOut(&discard{})
			cmd.SetErr(&discard{})

			err := cmd.Execute()

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, captured)
			assert.Equal(t, tt.wantMsg, captured.Message)
			assert.Equal(t, tt.wantI, captured.IssueID)
		})
	}
}

type discard struct{}

func (d *discard) Write(p []byte) (int, error) { return len(p), nil }
