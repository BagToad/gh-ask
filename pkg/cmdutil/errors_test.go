package cmdutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAuthError_DefaultMessage(t *testing.T) {
	err := &AuthError{}
	assert.Equal(t, "authentication required: run 'gh auth login' first", err.Error())
}

func TestAuthError_CustomMessage(t *testing.T) {
	err := &AuthError{Message: "token expired"}
	assert.Equal(t, "token expired", err.Error())
}

func TestConfigError_DefaultMessage(t *testing.T) {
	err := &ConfigError{}
	assert.Equal(t, "not configured: run 'gh ask setup' first", err.Error())
}

func TestConfigError_CustomMessage(t *testing.T) {
	err := &ConfigError{Message: "missing repo setting"}
	assert.Equal(t, "missing repo setting", err.Error())
}

func TestSentinelErrors_NotNil(t *testing.T) {
	assert.NotNil(t, SilentError)
	assert.NotNil(t, CancelError)
}
