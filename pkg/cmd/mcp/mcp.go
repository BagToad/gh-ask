package mcp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	internalmcp "github.com/bagtoad/gh-ask/internal/mcp"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

// MCPOptions holds the dependencies for the MCP command.
type MCPOptions struct {
	IO         *iostreams.IOStreams
	Config     func() (*config.Config, error)
	AuthToken  func() (string, error)
	HttpClient func() (*http.Client, error)
}

// NewCmdMCP creates the "mcp" subcommand.
func NewCmdMCP(f *cmdutil.Factory, runF func(*MCPOptions) error) *cobra.Command {
	opts := &MCPOptions{
		IO:         f.IOStreams,
		Config:     f.Config,
		AuthToken:  f.AuthToken,
		HttpClient: f.HttpClient,
	}

	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Start MCP server for agent communication",
		Annotations: map[string]string{
			"hidden": "true",
		},
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return mcpRun(opts)
		},
	}
	return cmd
}

func mcpRun(opts *MCPOptions) error {
	commFactory := func() (comm.Communicator, error) {
		cfg, err := opts.Config()
		if err != nil {
			return nil, err
		}
		owner, repo, err := comm.SplitRepo(cfg.Repo)
		if err != nil {
			return nil, err
		}

		var httpClient *http.Client
		identity := comm.Identity{Mode: "marker"}

		if cfg.BotLogin != "" {
			botToken, tokenErr := comm.TokenForUser(cfg.BotLogin, "")
			if tokenErr != nil {
				return nil, fmt.Errorf("bot auth: %w", tokenErr)
			}
			ownerToken, ownerErr := opts.AuthToken()
			if ownerErr != nil {
				return nil, fmt.Errorf("owner auth (needed for webhooks): %w", ownerErr)
			}
			httpClient = comm.TokenHTTPClient(botToken)
			identity = comm.Identity{Mode: "bot", BotLogin: cfg.BotLogin, Mention: cfg.Mention}

			return comm.NewGitHubComm(httpClient, botToken, ownerToken, owner, repo, identity), nil
		}

		httpClient, err = opts.HttpClient()
		if err != nil {
			return nil, err
		}
		authToken, err := opts.AuthToken()
		if err != nil {
			return nil, fmt.Errorf("auth token: %w", err)
		}

		return comm.NewGitHubComm(httpClient, authToken, "", owner, repo, identity), nil
	}

	srv := internalmcp.NewServer(commFactory, opts.Config)
	return srv.Run(context.Background(), &sdkmcp.StdioTransport{})
}
