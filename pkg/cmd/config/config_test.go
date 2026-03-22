package config

import (
	"os"
	"testing"
	"time"

	internalconfig "github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigRun_ViewConfig(t *testing.T) {
	ios, _, stdout, _ := iostreams.Test()

	cfg := &internalconfig.Config{
		Repo:     "user/.ask",
		Timeout:  time.Hour,
		BotLogin: "secret",
		Mention:  "@bot",
	}

	opts := &ConfigOptions{
		IO:     ios,
		Config: func() (*internalconfig.Config, error) { return cfg, nil },
		Args:   []string{},
	}

	err := configRun(opts)
	require.NoError(t, err)

	out := stdout.String()
	assert.Contains(t, out, "repo: user/.ask")
	assert.Contains(t, out, "timeout: 1h0m0s")
	assert.Contains(t, out, "bot_login: secret")
	assert.Contains(t, out, "mention: @bot")
}

func TestConfigRun_SetRepo(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	ios, _, _, _ := iostreams.Test()

	cfg := &internalconfig.Config{
		Repo:    "old/repo",
		Timeout: time.Hour,
	}

	opts := &ConfigOptions{
		IO:     ios,
		Config: func() (*internalconfig.Config, error) { return cfg, nil },
		Args:   []string{"set", "repo", "user/new-repo"},
	}

	err := configRun(opts)
	require.NoError(t, err)
	assert.Equal(t, "user/new-repo", cfg.Repo)

	// Verify saved config
	loaded, err := internalconfig.Load()
	require.NoError(t, err)
	assert.Equal(t, "user/new-repo", loaded.Repo)
}

func TestConfigRun_SetUnknownKey(t *testing.T) {
	ios, _, _, _ := iostreams.Test()

	cfg := &internalconfig.Config{}

	opts := &ConfigOptions{
		IO:     ios,
		Config: func() (*internalconfig.Config, error) { return cfg, nil },
		Args:   []string{"set", "unknown", "val"},
	}

	err := configRun(opts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown config key")
}

func TestNewCmdConfig(t *testing.T) {
	ios, _, _, _ := iostreams.Test()
	f := &cmdutil.Factory{
		IOStreams: ios,
		Config:   func() (*internalconfig.Config, error) { return &internalconfig.Config{}, nil },
	}

	var gotOpts *ConfigOptions
	cmd := NewCmdConfig(f, func(opts *ConfigOptions) error {
		gotOpts = opts
		return nil
	})

	cmd.SetArgs([]string{})
	cmd.SetOut(os.Stdout)
	err := cmd.Execute()
	require.NoError(t, err)
	assert.NotNil(t, gotOpts)
}
