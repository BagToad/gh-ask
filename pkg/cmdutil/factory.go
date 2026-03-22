package cmdutil

import (
	"net/http"

	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
)

// Factory provides shared dependencies to all commands.
type Factory struct {
	IOStreams   *iostreams.IOStreams
	HttpClient func() (*http.Client, error)
	Config     func() (*config.Config, error)
	AuthToken  func() (string, error)
	BaseRepo   func() (string, error) // returns "owner/repo" for the communication repo
}
