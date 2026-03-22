package cmdutil

import "errors"

// SilentError is an error that should cause a non-zero exit code
// but should not be printed to stderr (the command already printed output).
var SilentError = errors.New("SilentError")

// CancelError signals the user cancelled an interactive prompt.
var CancelError = errors.New("CancelError")

// AuthError indicates the user is not authenticated.
type AuthError struct {
	Message string
}

func (e *AuthError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "authentication required: run 'gh auth login' first"
}

// ConfigError indicates the tool is not configured.
type ConfigError struct {
	Message string
}

func (e *ConfigError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "not configured: run 'gh ask setup' first"
}
