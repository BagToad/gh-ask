package setup

import (
	"fmt"
	"time"

	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/spf13/cobra"
)

// Prompter abstracts interactive prompts for testing.
type Prompter interface {
	Input(prompt, defaultVal string) (string, error)
	Confirm(prompt string, defaultVal bool) (bool, error)
}

// SetupOptions holds all dependencies for the setup command.
type SetupOptions struct {
	IO        *iostreams.IOStreams
	Config    func() (*config.Config, error)
	AuthToken func() (string, error)
	Prompter  Prompter
}

// NewCmdSetup creates the "setup" cobra command.
func NewCmdSetup(f *cmdutil.Factory, runF func(*SetupOptions) error) *cobra.Command {
	opts := &SetupOptions{
		IO:        f.IOStreams,
		Config:    f.Config,
		AuthToken: f.AuthToken,
	}

	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Configure gh-ask for first use",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return setupRun(opts)
		},
	}
	return cmd
}

func setupRun(opts *SetupOptions) error {
	// 1. Check auth token
	token, err := opts.AuthToken()
	if err != nil || token == "" {
		return &cmdutil.AuthError{Message: "authentication required: run 'gh auth login' first"}
	}

	// 2. Prompt for repo name
	repo, err := opts.Prompter.Input("Repository (owner/repo)", token+"/.ask")
	if err != nil {
		return err
	}

	// 3. Prompt for timeout
	timeoutStr, err := opts.Prompter.Input("Timeout", "1h")
	if err != nil {
		return err
	}

	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		return fmt.Errorf("invalid timeout %q: %w", timeoutStr, err)
	}

	// 4. Save config
	cfg := &config.Config{
		Repo:    repo,
		Timeout: timeout,
	}
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	// 5. Print success
	fmt.Fprintf(opts.IO.ErrOut, "✓ Configuration saved to %s\n", config.DefaultPath())
	return nil
}
