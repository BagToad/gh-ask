package cmd

import (
	"github.com/bagtoad/gh-ask/pkg/cmd/ask"
	configCmd "github.com/bagtoad/gh-ask/pkg/cmd/config"
	mcpCmd "github.com/bagtoad/gh-ask/pkg/cmd/mcp"
	"github.com/bagtoad/gh-ask/pkg/cmd/post"
	"github.com/bagtoad/gh-ask/pkg/cmd/setup"
	"github.com/bagtoad/gh-ask/pkg/cmd/status"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewRootCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gh-ask",
		Short: "Agent ↔ human communication via GitHub Issues",
		Long: "gh-ask enables agents to ask questions and receive replies from users via GitHub Issues.\n" +
			"Messages appear as issue comments; users reply via GitHub Mobile or web.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.AddCommand(ask.NewCmdAsk(f, nil))
	cmd.AddCommand(post.NewCmdPost(f, nil))
	cmd.AddCommand(setup.NewCmdSetup(f, nil))
	cmd.AddCommand(configCmd.NewCmdConfig(f, nil))
	cmd.AddCommand(status.NewCmdStatus(f, nil))
	cmd.AddCommand(mcpCmd.NewCmdMCP(f, nil))

	return cmd
}
