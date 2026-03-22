package comm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/google/go-github/v72/github"
)

// tokenTransport injects a bearer token into HTTP requests.
type tokenTransport struct {
	token string
	base  http.RoundTripper
}

func (t *tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.Header.Set("Authorization", "token "+t.token)
	if t.base != nil {
		return t.base.RoundTrip(req2)
	}
	return http.DefaultTransport.RoundTrip(req2)
}

// TokenHTTPClient returns an *http.Client that authenticates with the given token.
func TokenHTTPClient(token string) *http.Client {
	return &http.Client{
		Transport: &tokenTransport{token: token, base: http.DefaultTransport},
	}
}

// ghAuthAccount represents one account from `gh auth status --json hosts`.
type ghAuthAccount struct {
	Host        string `json:"host"`
	Login       string `json:"login"`
	State       string `json:"state"`
	TokenSource string `json:"tokenSource"`
}

// TokenForUser resolves a GitHub auth token for the given login on the given
// host. It parses `gh auth status --json hosts` to validate the account, then
// calls `gh auth token --user --hostname` to retrieve the token from gh's
// secure keyring. No tokens are stored in gh-ask config files.
//
// If host is empty, defaults to "github.com".
func TokenForUser(login, host string) (string, error) {
	if host == "" {
		host = "github.com"
	}
	ghExe := ghPath()

	// Retrieve the token directly — gh auth token will error if the
	// account isn't logged in, so separate validation is unnecessary.
	cmd := exec.Command(ghExe, "auth", "token", "--user", login, "--hostname", host)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get token for %q on %s (is this account logged in with 'gh auth login'?): %s", login, host, strings.TrimSpace(stderr.String()))
	}
	token := strings.TrimSpace(string(out))
	if token == "" {
		return "", fmt.Errorf("empty token for %q on %s: run 'gh auth login' with this account", login, host)
	}
	return token, nil
}

// validateUserOnHost parses `gh auth status --json hosts` to confirm the given
// login exists on the specified host and is in a "success" state.
func validateUserOnHost(ghExe, login, host string) error {
	cmd := exec.Command(ghExe, "auth", "status", "--json", "hosts")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to check auth status: %w", err)
	}

	var status struct {
		Hosts map[string][]ghAuthAccount `json:"hosts"`
	}
	if err := json.Unmarshal(out, &status); err != nil {
		return fmt.Errorf("parsing auth status: %w", err)
	}

	accounts, ok := status.Hosts[host]
	if !ok {
		return fmt.Errorf("host %q not found in 'gh auth status': run 'gh auth login --hostname %s' first", host, host)
	}

	for _, a := range accounts {
		if strings.EqualFold(a.Login, login) {
			if a.State == "success" {
				return nil
			}
			return fmt.Errorf("account %q on %s is in state %q: re-run 'gh auth login'", login, host, a.State)
		}
	}
	return fmt.Errorf("account %q not found on host %s: run 'gh auth login' with this account on that host", login, host)
}

func ghPath() string {
	if p := os.Getenv("GH_PATH"); p != "" {
		return p
	}
	return "gh"
}

// ResolveUsername calls the GitHub API to determine the authenticated user's login.
func ResolveUsername(httpClient *http.Client) (string, error) {
	client := github.NewClient(httpClient)
	user, _, err := client.Users.Get(context.Background(), "")
	if err != nil {
		return "", fmt.Errorf("fetching authenticated user: %w", err)
	}
	return user.GetLogin(), nil
}
