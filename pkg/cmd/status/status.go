package status

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/spf13/cobra"
)

// StatusOptions holds all dependencies for the status command.
type StatusOptions struct {
	IO     *iostreams.IOStreams
	Comm   comm.Communicator
	Config func() (*config.Config, error)
}

// NewCmdStatus creates the "status" cobra command.
func NewCmdStatus(f *cmdutil.Factory, runF func(*StatusOptions) error) *cobra.Command {
	opts := &StatusOptions{
		IO:     f.IOStreams,
		Config: f.Config,
	}

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show active conversations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}

			if opts.Comm == nil {
				c, err := buildComm(f)
				if err != nil {
					return err
				}
				opts.Comm = c
			}

			return statusRun(opts)
		},
	}
	return cmd
}

func statusRun(opts *StatusOptions) error {
	// 1. Load config, check Repo
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	if cfg.Repo == "" {
		return &cmdutil.ConfigError{Message: "not configured: run 'gh ask setup' first"}
	}

	// 2. List open issues
	issues, err := opts.Comm.ListOpenIssues(context.Background())
	if err != nil {
		return fmt.Errorf("listing issues: %w", err)
	}

	// 3. No issues
	if len(issues) == 0 {
		fmt.Fprintln(opts.IO.Out, "No active conversations.")
		return nil
	}

	// 4. Print table
	for _, issue := range issues {
		fmt.Fprintf(opts.IO.Out, "#%d\t%s\t(last activity: %s)\n",
			issue.Number, issue.Title, issue.LastActivity.Format(time.RFC3339))
	}
	return nil
}

// buildComm creates a Communicator from Factory dependencies.
func buildComm(f *cmdutil.Factory) (comm.Communicator, error) {
	cfg, err := f.Config()
	if err != nil {
		return nil, err
	}
	if cfg.Repo == "" {
		return nil, &cmdutil.ConfigError{Message: "not configured: run 'gh ask setup' first"}
	}
	owner, repo, err := comm.SplitRepo(cfg.Repo)
	if err != nil {
		return nil, fmt.Errorf("invalid repo %q: %w", cfg.Repo, err)
	}

	var httpClient *http.Client
	identity := comm.Identity{Mode: "marker"}

	if cfg.BotLogin != "" {
		botToken, tokenErr := comm.TokenForUser(cfg.BotLogin, "")
		if tokenErr != nil {
			return nil, fmt.Errorf("bot auth: %w", tokenErr)
		}
		httpClient = comm.TokenHTTPClient(botToken)
		identity = comm.Identity{Mode: "bot", BotLogin: cfg.BotLogin, Mention: cfg.Mention}

		return comm.NewGitHubComm(httpClient, botToken, "", owner, repo, identity), nil
	}

	httpClient, err = f.HttpClient()
	if err != nil {
		return nil, err
	}
	authToken, err := f.AuthToken()
	if err != nil {
		return nil, fmt.Errorf("auth token: %w", err)
	}

	return comm.NewGitHubComm(httpClient, authToken, "", owner, repo, identity), nil
}
