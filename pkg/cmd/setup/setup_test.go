package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockPrompter struct {
	InputFunc   func(string, string) (string, error)
	ConfirmFunc func(string, bool) (bool, error)
}

func (m *mockPrompter) Input(prompt, defaultVal string) (string, error) {
	if m.InputFunc != nil {
		return m.InputFunc(prompt, defaultVal)
	}
	return defaultVal, nil
}

func (m *mockPrompter) Confirm(prompt string, defaultVal bool) (bool, error) {
	if m.ConfirmFunc != nil {
		return m.ConfirmFunc(prompt, defaultVal)
	}
	return defaultVal, nil
}

func TestSetupRun_Success(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	ios, _, _, stderr := iostreams.Test()

	opts := &SetupOptions{
		IO:        ios,
		AuthToken: func() (string, error) { return "test-token", nil },
		Config: func() (*config.Config, error) {
			return config.Load()
		},
		Prompter: &mockPrompter{
			InputFunc: func(prompt, defaultVal string) (string, error) {
				switch {
				case prompt == "Repository (owner/repo)":
					return "user/.ask", nil
				case prompt == "Timeout":
					return "1h", nil
				default:
					return defaultVal, nil
				}
			},
		},
	}

	err := setupRun(opts)
	require.NoError(t, err)

	// Verify config was saved
	cfgPath := filepath.Join(tmpDir, "gh-ask", "config.yaml")
	assert.FileExists(t, cfgPath)

	// Verify success message
	assert.Contains(t, stderr.String(), "✓ Configuration saved to")

	// Verify saved config can be loaded
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, "user/.ask", cfg.Repo)
}

func TestSetupRun_NoAuth(t *testing.T) {
	ios, _, _, _ := iostreams.Test()

	opts := &SetupOptions{
		IO:        ios,
		AuthToken: func() (string, error) { return "", fmt.Errorf("no token") },
		Config: func() (*config.Config, error) {
			return config.Load()
		},
		Prompter: &mockPrompter{},
	}

	err := setupRun(opts)
	require.Error(t, err)

	var authErr *cmdutil.AuthError
	assert.ErrorAs(t, err, &authErr)
}

func TestNewCmdSetup(t *testing.T) {
	ios, _, _, _ := iostreams.Test()
	f := &cmdutil.Factory{
		IOStreams:  ios,
		Config:    func() (*config.Config, error) { return &config.Config{}, nil },
		AuthToken: func() (string, error) { return "tok", nil },
	}

	var gotOpts *SetupOptions
	cmd := NewCmdSetup(f, func(opts *SetupOptions) error {
		gotOpts = opts
		return nil
	})

	cmd.SetArgs([]string{})
	cmd.SetOut(os.Stdout)
	err := cmd.Execute()
	require.NoError(t, err)
	assert.NotNil(t, gotOpts)
}
