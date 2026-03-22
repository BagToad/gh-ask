package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/cli/go-gh/v2/pkg/auth"

	cmd "github.com/bagtoad/gh-ask/pkg/cmd"
	"github.com/bagtoad/gh-ask/internal/config"
	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
)

func main() {
	if err := run(); err != nil {
		if !errors.Is(err, cmdutil.SilentError) {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		os.Exit(1)
	}
}

func run() error {
	ios := iostreams.System()

	f := &cmdutil.Factory{
		IOStreams: ios,
		HttpClient: func() (*http.Client, error) {
			token, err := authToken()
			if err != nil {
				return nil, err
			}
			return oauth2Client(token), nil
		},
		Config: func() (*config.Config, error) {
			return config.Load()
		},
		AuthToken: authToken,
	}

	rootCmd := cmd.NewRootCmd(f)
	return rootCmd.Execute()
}

func authToken() (string, error) {
	token, _ := auth.TokenForHost("github.com")
	if token == "" {
		return "", &cmdutil.AuthError{}
	}
	return token, nil
}

type tokenTransport struct {
	token string
	base  http.RoundTripper
}

func (t *tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.Header.Set("Authorization", "token "+t.token)
	return t.base.RoundTrip(req2)
}

func oauth2Client(token string) *http.Client {
	return &http.Client{
		Transport: &tokenTransport{token: token, base: http.DefaultTransport},
	}
}
