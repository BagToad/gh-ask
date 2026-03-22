package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Repo     string        `mapstructure:"repo"`
	Timeout  time.Duration `mapstructure:"timeout"`
	BotToken string        `mapstructure:"bot_token"`
	Mention  string        `mapstructure:"mention"`
}

// Load reads configuration from file and environment, returning a Config.
// Each call creates its own Viper instance for isolation.
func Load() (*Config, error) {
	v := viper.New()

	v.SetDefault("repo", "")
	v.SetDefault("timeout", time.Hour)
	v.SetDefault("bot_token", "")
	v.SetDefault("mention", "")

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(configDir())

	v.SetEnvPrefix("GH_ASK")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}
	return &cfg, nil
}

// Save writes cfg to the Viper-managed config file, creating the directory if needed.
func Save(cfg *Config) error {
	v := viper.New()

	dir := configDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(dir)
	v.SetConfigFile(filepath.Join(dir, "config.yaml"))

	v.Set("repo", cfg.Repo)
	v.Set("timeout", cfg.Timeout)
	v.Set("bot_token", cfg.BotToken)
	v.Set("mention", cfg.Mention)

	if err := v.WriteConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) {
			return v.SafeWriteConfig()
		}
		// WriteConfig returns a plain error when file doesn't exist; try SafeWrite as fallback.
		if os.IsNotExist(err) {
			return v.SafeWriteConfig()
		}
		return v.SafeWriteConfig()
	}
	return nil
}

// DefaultPath returns the expected config file path.
func DefaultPath() string {
	return filepath.Join(configDir(), "config.yaml")
}

func configDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "gh-ask")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(".", "gh-ask")
	}
	return filepath.Join(dir, "gh-ask")
}
