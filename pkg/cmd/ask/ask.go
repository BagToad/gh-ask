package ask

import (
	"context"
	"fmt"
	"time"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/spf13/cobra"
)

type AskOptions struct {
	IO     *iostreams.IOStreams
	Config func() (*config.Config, error)
	Comm   comm.Communicator

	Question string
	Context  string
	IssueID  int
	Timeout  time.Duration
}

func NewCmdAsk(f *cmdutil.Factory, runF func(*AskOptions) error) *cobra.Command {
	opts := &AskOptions{
		IO:     f.IOStreams,
		Config: f.Config,
	}

	cmd := &cobra.Command{
		Use:   "ask <question>",
		Short: "Ask the user a question and wait for their reply",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Question = args[0]

			if runF != nil {
				return runF(opts)
			}

			// Lazily construct Communicator from Factory deps in production
			if opts.Comm == nil {
				c, err := buildComm(f)
				if err != nil {
					return err
				}
				opts.Comm = c
			}

			return askRun(opts)
		},
	}

	cmd.Flags().IntVarP(&opts.IssueID, "issue", "i", 0, "Issue number to post on")
	cmd.Flags().DurationVarP(&opts.Timeout, "timeout", "t", 0, "How long to wait for a reply")
	cmd.Flags().StringVarP(&opts.Context, "context", "c", "", "Context for new issues")

	return cmd
}

func askRun(opts *AskOptions) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	if cfg.Repo == "" {
		return &cmdutil.ConfigError{Message: "repo not configured: run 'gh ask setup' first"}
	}

	if opts.Timeout == 0 {
		opts.Timeout = cfg.Timeout
	}

	ctx := context.Background()
	issueNum := opts.IssueID

	if issueNum == 0 {
		body := opts.Context
		if body == "" {
			body = "Agent communication thread"
		}
		issue, err := opts.Comm.CreateIssue(ctx, "🤖 Agent Question", body)
		if err != nil {
			return fmt.Errorf("creating issue: %w", err)
		}
		if issue == nil {
			return fmt.Errorf("creating issue: received nil issue")
		}
		issueNum = issue.Number
	}

	commentID, err := opts.Comm.PostComment(ctx, issueNum, opts.Question)
	if err != nil {
		return fmt.Errorf("posting comment: %w", err)
	}

	fmt.Fprintf(opts.IO.ErrOut, "⏳ Waiting for reply on issue #%d...\n", issueNum)

	reply, err := opts.Comm.WaitForReply(ctx, issueNum, commentID, opts.Timeout)
	if err != nil {
		fmt.Fprintf(opts.IO.ErrOut, "error: %v\n", err)
		return err
	}

	fmt.Fprintln(opts.IO.Out, reply)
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
	httpClient, err := f.HttpClient()
	if err != nil {
		return nil, err
	}
	identity := comm.Identity{Mode: "marker"}
	if cfg.BotToken != "" {
		identity = comm.Identity{Mode: "bot", BotLogin: "gh-ask-bot", Mention: cfg.Mention}
	}
	return comm.NewGitHubComm(httpClient, owner, repo, identity), nil
}
