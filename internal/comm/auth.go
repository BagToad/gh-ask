package comm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/google/go-github/v60/github"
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

// TokenForUser resolves a GitHub auth token for the given username by shelling
// out to `gh auth token --user <login>`. This leverages gh's secure keyring storage
// so tokens never need to be stored in gh-ask config files.
func TokenForUser(login string) (string, error) {
	ghExe := ghPath()

	// Validate the account is logged in by checking gh auth status.
	if err := validateUserLoggedIn(ghExe, login); err != nil {
		return "", err
	}

	cmd := exec.Command(ghExe, "auth", "token", "--user", login)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get token for user %q: %w", login, err)
	}
	token := strings.TrimSpace(string(out))
	if token == "" {
		return "", fmt.Errorf("no token found for user %q: run 'gh auth login' with this account first", login)
	}
	return token, nil
}

// validateUserLoggedIn parses `gh auth status --json hosts` to confirm
// the given login exists and is in a "success" state.
func validateUserLoggedIn(ghExe, login string) error {
	cmd := exec.Command(ghExe, "auth", "status", "--json", "hosts")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to check auth status: %w", err)
	}

	var status struct {
		Hosts map[string][]struct {
			Login string `json:"login"`
			State string `json:"state"`
		} `json:"hosts"`
	}
	if err := json.Unmarshal(out, &status); err != nil {
		return fmt.Errorf("parsing auth status: %w", err)
	}

	for _, accounts := range status.Hosts {
		for _, a := range accounts {
			if strings.EqualFold(a.Login, login) {
				if a.State == "success" {
					return nil
				}
				return fmt.Errorf("account %q is in state %q: re-run 'gh auth login' for this account", login, a.State)
			}
		}
	}
	return fmt.Errorf("account %q not found in 'gh auth status': run 'gh auth login' with this account first", login)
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
