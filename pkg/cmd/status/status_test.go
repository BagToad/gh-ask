package status

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusRun_NoActiveIssues(t *testing.T) {
	ios, _, stdout, _ := iostreams.Test()

	opts := &StatusOptions{
		IO:     ios,
		Config: func() (*config.Config, error) { return &config.Config{Repo: "user/.ask"}, nil },
		Comm: &comm.MockCommunicator{
			ListOpenIssuesFunc: func(ctx context.Context) ([]comm.Issue, error) {
				return []comm.Issue{}, nil
			},
		},
	}

	err := statusRun(opts)
	require.NoError(t, err)
	assert.Contains(t, stdout.String(), "No active conversations.")
}

func TestStatusRun_ActiveIssues(t *testing.T) {
	ios, _, stdout, _ := iostreams.Test()

	now := time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)
	opts := &StatusOptions{
		IO:     ios,
		Config: func() (*config.Config, error) { return &config.Config{Repo: "user/.ask"}, nil },
		Comm: &comm.MockCommunicator{
			ListOpenIssuesFunc: func(ctx context.Context) ([]comm.Issue, error) {
				return []comm.Issue{
					{Number: 1, Title: "First question", LastActivity: now},
					{Number: 42, Title: "Second question", LastActivity: now.Add(-time.Hour)},
				}, nil
			},
		},
	}

	err := statusRun(opts)
	require.NoError(t, err)

	out := stdout.String()
	assert.Contains(t, out, "#1")
	assert.Contains(t, out, "First question")
	assert.Contains(t, out, "#42")
	assert.Contains(t, out, "Second question")
}

func TestStatusRun_UnconfiguredRepo(t *testing.T) {
	ios, _, _, _ := iostreams.Test()

	opts := &StatusOptions{
		IO:     ios,
		Config: func() (*config.Config, error) { return &config.Config{Repo: ""}, nil },
		Comm:   &comm.MockCommunicator{},
	}

	err := statusRun(opts)
	require.Error(t, err)

	var cfgErr *cmdutil.ConfigError
	assert.ErrorAs(t, err, &cfgErr)
}

func TestNewCmdStatus(t *testing.T) {
	ios, _, _, _ := iostreams.Test()
	f := &cmdutil.Factory{
		IOStreams: ios,
		Config:   func() (*config.Config, error) { return &config.Config{Repo: "user/.ask"}, nil },
	}

	var gotOpts *StatusOptions
	cmd := NewCmdStatus(f, func(opts *StatusOptions) error {
		gotOpts = opts
		return nil
	})

	cmd.SetArgs([]string{})
	cmd.SetOut(os.Stdout)
	err := cmd.Execute()
	require.NoError(t, err)
	assert.NotNil(t, gotOpts)
}
