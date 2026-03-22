package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T)
		check   func(t *testing.T, cfg *Config)
		wantErr bool
	}{
		{
			name: "defaults when no config file exists",
			setup: func(t *testing.T) {
				t.Helper()
				// Point XDG to an empty temp dir so no config file is found.
				t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			},
			check: func(t *testing.T, cfg *Config) {
				t.Helper()
				assert.Equal(t, "", cfg.Repo)
				assert.Equal(t, time.Hour, cfg.Timeout)
				assert.Equal(t, "", cfg.BotLogin)
				assert.Equal(t, "", cfg.Mention)
			},
		},
		{
			name: "loads values from YAML file",
			setup: func(t *testing.T) {
				t.Helper()
				dir := t.TempDir()
				cfgDir := filepath.Join(dir, "gh-ask")
				require.NoError(t, os.MkdirAll(cfgDir, 0o755))

				data := []byte("repo: owner/repo\ntimeout: 30m\nbot_login: secret\nmention: \"@bot\"\n")
				require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.yaml"), data, 0o644))

				t.Setenv("XDG_CONFIG_HOME", dir)
			},
			check: func(t *testing.T, cfg *Config) {
				t.Helper()
				assert.Equal(t, "owner/repo", cfg.Repo)
				assert.Equal(t, 30*time.Minute, cfg.Timeout)
				assert.Equal(t, "secret", cfg.BotLogin)
				assert.Equal(t, "@bot", cfg.Mention)
			},
		},
		{
			name: "env var overrides file value",
			setup: func(t *testing.T) {
				t.Helper()
				dir := t.TempDir()
				cfgDir := filepath.Join(dir, "gh-ask")
				require.NoError(t, os.MkdirAll(cfgDir, 0o755))

				data := []byte("timeout: 30m\n")
				require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.yaml"), data, 0o644))

				t.Setenv("XDG_CONFIG_HOME", dir)
				t.Setenv("GH_ASK_TIMEOUT", "5m")
			},
			check: func(t *testing.T, cfg *Config) {
				t.Helper()
				assert.Equal(t, 5*time.Minute, cfg.Timeout)
			},
		},
		{
			name: "empty repo is not an error",
			setup: func(t *testing.T) {
				t.Helper()
				t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			},
			check: func(t *testing.T, cfg *Config) {
				t.Helper()
				assert.Equal(t, "", cfg.Repo)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup(t)

			cfg, err := Load()
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			tc.check(t, cfg)
		})
	}
}

func TestSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	original := &Config{
		Repo:     "myorg/myrepo",
		Timeout:  15 * time.Minute,
		BotLogin: "tok_123",
		Mention:  "@helper",
	}

	require.NoError(t, Save(original))

	// Verify the file was created.
	path := filepath.Join(dir, "gh-ask", "config.yaml")
	_, err := os.Stat(path)
	require.NoError(t, err, "config file should exist after Save")

	loaded, err := Load()
	require.NoError(t, err)

	assert.Equal(t, original.Repo, loaded.Repo)
	assert.Equal(t, original.Timeout, loaded.Timeout)
	assert.Equal(t, original.BotLogin, loaded.BotLogin)
	assert.Equal(t, original.Mention, loaded.Mention)
}
