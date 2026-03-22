package ask

import (
	"context"
	"testing"
	"time"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAskRun(t *testing.T) {
	tests := []struct {
		name           string
		opts           *AskOptions
		wantStdout     string
		wantStderr     string
		wantErr        string
		createCalled   bool
		postIssueNum   int
		waitTimeout    time.Duration
	}{
		{
			name: "basic question creates issue and waits",
			opts: &AskOptions{
				Question: "approve?",
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "owner/repo", Timeout: time.Hour}, nil
				},
				Comm: &comm.MockCommunicator{
					CreateIssueFunc: func(ctx context.Context, title, body string) (*comm.Issue, error) {
						return &comm.Issue{Number: 1}, nil
					},
					PostCommentFunc: func(ctx context.Context, issueNum int, body string) (int64, error) {
						return 100, nil
					},
					WaitForReplyFunc: func(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
						return "yes", nil
					},
				},
			},
			wantStdout: "yes\n",
			wantStderr: "⏳ Waiting for reply on issue #1...\n",
		},
		{
			name: "question on existing issue",
			opts: &AskOptions{
				Question: "continue?",
				IssueID:  5,
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "owner/repo", Timeout: time.Hour}, nil
				},
				Comm: &comm.MockCommunicator{
					CreateIssueFunc: func(ctx context.Context, title, body string) (*comm.Issue, error) {
						t.Fatal("CreateIssue should not be called")
						return nil, nil
					},
					PostCommentFunc: func(ctx context.Context, issueNum int, body string) (int64, error) {
						assert.Equal(t, 5, issueNum)
						return 200, nil
					},
					WaitForReplyFunc: func(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
						assert.Equal(t, 5, issueNum)
						return "ok", nil
					},
				},
			},
			wantStdout: "ok\n",
			wantStderr: "⏳ Waiting for reply on issue #5...\n",
		},
		{
			name: "timeout from config",
			opts: &AskOptions{
				Question: "ready?",
				IssueID:  1,
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "owner/repo", Timeout: 30 * time.Minute}, nil
				},
				Comm: &comm.MockCommunicator{
					PostCommentFunc: func(ctx context.Context, issueNum int, body string) (int64, error) {
						return 10, nil
					},
					WaitForReplyFunc: func(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
						assert.Equal(t, 30*time.Minute, timeout)
						return "yep", nil
					},
				},
			},
			wantStdout: "yep\n",
		},
		{
			name: "timeout flag overrides config",
			opts: &AskOptions{
				Question: "ready?",
				IssueID:  1,
				Timeout:  10 * time.Minute,
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "owner/repo", Timeout: time.Hour}, nil
				},
				Comm: &comm.MockCommunicator{
					PostCommentFunc: func(ctx context.Context, issueNum int, body string) (int64, error) {
						return 10, nil
					},
					WaitForReplyFunc: func(ctx context.Context, issueNum int, afterCommentID int64, timeout time.Duration) (string, error) {
						assert.Equal(t, 10*time.Minute, timeout)
						return "done", nil
					},
				},
			},
			wantStdout: "done\n",
		},
		{
			name: "unconfigured repo",
			opts: &AskOptions{
				Question: "hello?",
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
			ios, _, stdout, stderr := iostreams.Test()
			tt.opts.IO = ios

			err := askRun(tt.opts)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				var cfgErr *cmdutil.ConfigError
				assert.ErrorAs(t, err, &cfgErr)
				return
			}

			require.NoError(t, err)
			if tt.wantStdout != "" {
				assert.Equal(t, tt.wantStdout, stdout.String())
			}
			if tt.wantStderr != "" {
				assert.Equal(t, tt.wantStderr, stderr.String())
			}
		})
	}
}

func TestNewCmdAsk_Args(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
		wantQ   string
		wantI   int
		wantT   time.Duration
		wantC   string
	}{
		{
			name:  "basic question",
			args:  []string{"what?"},
			wantQ: "what?",
		},
		{
			name:  "with all flags",
			args:  []string{"--issue", "5", "--timeout", "10m", "--context", "ctx", "proceed?"},
			wantQ: "proceed?",
			wantI: 5,
			wantT: 10 * time.Minute,
			wantC: "ctx",
		},
		{
			name:    "missing question argument",
			args:    []string{},
			wantErr: "accepts 1 arg(s), received 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var captured *AskOptions
			f := &cmdutil.Factory{
				IOStreams: func() *iostreams.IOStreams { ios, _, _, _ := iostreams.Test(); return ios }(),
				Config: func() (*config.Config, error) {
					return &config.Config{Repo: "o/r", Timeout: time.Hour}, nil
				},
			}

			cmd := NewCmdAsk(f, func(opts *AskOptions) error {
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
			assert.Equal(t, tt.wantQ, captured.Question)
			assert.Equal(t, tt.wantI, captured.IssueID)
			assert.Equal(t, tt.wantT, captured.Timeout)
			assert.Equal(t, tt.wantC, captured.Context)
		})
	}
}

type discard struct{}

func (d *discard) Write(p []byte) (int, error) { return len(p), nil }
