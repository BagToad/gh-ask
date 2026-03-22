package config

import (
	"fmt"
	"time"

	internalconfig "github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/spf13/cobra"
)

// ConfigOptions holds all dependencies for the config command.
type ConfigOptions struct {
	IO     *iostreams.IOStreams
	Config func() (*internalconfig.Config, error)
	Args   []string
}

// NewCmdConfig creates the "config" cobra command.
func NewCmdConfig(f *cmdutil.Factory, runF func(*ConfigOptions) error) *cobra.Command {
	opts := &ConfigOptions{
		IO:     f.IOStreams,
		Config: f.Config,
	}

	cmd := &cobra.Command{
		Use:   "config [set <key> <value>]",
		Short: "View or edit configuration",
		Args:  cobra.MaximumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Args = args
			if runF != nil {
				return runF(opts)
			}
			return configRun(opts)
		},
	}
	return cmd
}

func configRun(opts *ConfigOptions) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}

	// No args: display current config
	if len(opts.Args) == 0 {
		fmt.Fprintf(opts.IO.Out, "repo: %s\n", cfg.Repo)
		fmt.Fprintf(opts.IO.Out, "timeout: %s\n", cfg.Timeout)
		fmt.Fprintf(opts.IO.Out, "bot_login: %s\n", cfg.BotLogin)
		fmt.Fprintf(opts.IO.Out, "mention: %s\n", cfg.Mention)
		return nil
	}

	// "set" subcommand
	if opts.Args[0] != "set" || len(opts.Args) != 3 {
		return fmt.Errorf("usage: config set <key> <value>")
	}

	key := opts.Args[1]
	value := opts.Args[2]

	switch key {
	case "repo":
		cfg.Repo = value
	case "timeout":
		d, err := time.ParseDuration(value)
		if err != nil {
			return fmt.Errorf("invalid timeout %q: %w", value, err)
		}
		cfg.Timeout = d
	case "bot_login":
		cfg.BotLogin = value
	case "mention":
		cfg.Mention = value
	default:
		return fmt.Errorf("unknown config key %q; supported keys: repo, timeout, bot_login, mention", key)
	}

	if err := internalconfig.Save(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Fprintf(opts.IO.ErrOut, "✓ Set %s to %q\n", key, value)
	return nil
}
