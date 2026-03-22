package post

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/spf13/cobra"
)

type PostOptions struct {
	IO     *iostreams.IOStreams
	Config func() (*config.Config, error)
	Comm   comm.Communicator

	Message string
	IssueID int
}

func NewCmdPost(f *cmdutil.Factory, runF func(*PostOptions) error) *cobra.Command {
	opts := &PostOptions{
		IO:     f.IOStreams,
		Config: f.Config,
	}

	cmd := &cobra.Command{
		Use:   "post <message>",
		Short: "Send a notification without waiting for a reply",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Message = args[0]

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

			return postRun(opts)
		},
	}

	cmd.Flags().IntVarP(&opts.IssueID, "issue", "i", 0, "Issue number to post on")

	return cmd
}

func postRun(opts *PostOptions) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	if cfg.Repo == "" {
		return &cmdutil.ConfigError{Message: "repo not configured: run 'gh ask setup' first"}
	}

	ctx := context.Background()
	issueNum := opts.IssueID

	if issueNum == 0 {
		issue, err := opts.Comm.CreateIssue(ctx, "📢 Agent Notification", "Agent communication thread")
		if err != nil {
			return fmt.Errorf("creating issue: %w", err)
		}
		if issue == nil {
			return fmt.Errorf("creating issue: received nil issue")
		}
		issueNum = issue.Number
	}

	_, err = opts.Comm.PostComment(ctx, issueNum, opts.Message)
	if err != nil {
		return fmt.Errorf("posting comment: %w", err)
	}

	fmt.Fprintf(opts.IO.ErrOut, "✓ Notification posted on issue #%d\n", issueNum)
	return nil
}

// buildComm creates a Communicator from Factory dependencies.
func buildComm(f *cmdutil.Factory) (comm.Communicator, error) {
	cfg, err := f.Config()
	if err != nil {
		return nil, err
	}
	if cfg.Repo == "" {
		return nil, &cmdutil.ConfigError{Message: "repo not configured: run 'gh ask setup' first"}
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
