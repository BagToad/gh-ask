package comm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// webhookEvent represents an issue_comment event received via the WebSocket relay.
type webhookEvent struct {
	Action string `json:"action"`
	Issue  struct {
		Number int `json:"number"`
	} `json:"issue"`
	Comment struct {
		ID   int64  `json:"id"`
		Body string `json:"body"`
		User struct {
			Login string `json:"login"`
		} `json:"user"`
	} `json:"comment"`
}

// wsEnvelope is the wrapper GitHub sends over the WebSocket.
type wsEnvelope struct {
	Header http.Header     `json:"Header"`
	Body   json.RawMessage `json:"Body"`
}

// hookResponse is the response from creating a CLI webhook.
type hookResponse struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	WsURL string `json:"ws_url"`
}

var ackJSON = []byte(`{"Status":200,"Header":{},"Body":"ok"}`)

func createWebhook(ctx context.Context, httpClient *http.Client, apiBase, owner, repo, authToken string, events []string) (hookResponse, error) {
	payload := map[string]interface{}{
		"name":   "cli",
		"events": events,
		"active": false,
		"config": map[string]string{"content_type": "json"},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return hookResponse{}, fmt.Errorf("marshalling webhook payload: %w", err)
	}

	url := fmt.Sprintf("%s/repos/%s/%s/hooks", apiBase, owner, repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return hookResponse{}, err
	}
	req.Header.Set("Authorization", "token "+authToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return hookResponse{}, fmt.Errorf("creating webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return hookResponse{}, fmt.Errorf("creating webhook: HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	var hr hookResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		return hookResponse{}, fmt.Errorf("decoding webhook response: %w", err)
	}
	return hr, nil
}

func activateWebhook(ctx context.Context, httpClient *http.Client, hookURL, authToken string) error {
	body := bytes.NewReader([]byte(`{"active":true}`))
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, hookURL, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+authToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("activating webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("activating webhook: HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

func deleteWebhook(ctx context.Context, httpClient *http.Client, hookURL, authToken string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, hookURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+authToken)

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("deleting webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("deleting webhook: HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// isAgentWebhookComment checks whether a webhook event comment was authored by the agent.
func isAgentWebhookComment(ev webhookEvent, identity Identity) bool {
	switch identity.Mode {
	case "marker":
		return strings.Contains(ev.Comment.Body, identity.Marker)
	case "bot":
		return ev.Comment.User.Login == identity.BotLogin
	default:
		return false
	}
}

func waitForReplyViaWebhook(
	ctx context.Context,
	httpClient *http.Client,
	apiBase, owner, repo, authToken string,
	issueNum int,
	afterCommentID int64,
	identity Identity,
	timeout time.Duration,
) (string, error) {
	if identity.Marker == "" {
		identity.Marker = defaultMarker
	}

	hook, err := createWebhook(ctx, httpClient, apiBase, owner, repo, authToken, []string{"issue_comment"})
	if err != nil {
		return "", fmt.Errorf("setting up webhook relay: %w", err)
	}
	defer deleteWebhook(context.Background(), httpClient, hook.URL, authToken) //nolint:errcheck

	if hook.WsURL == "" {
		return "", fmt.Errorf("webhook relay: no ws_url returned (is this a GitHub.com repo?)")
	}

	wsCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, _, err := websocket.Dial(wsCtx, hook.WsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": []string{"token " + authToken}},
	})
	if err != nil {
		return "", fmt.Errorf("connecting to webhook relay: %w", err)
	}
	defer conn.CloseNow() //nolint:errcheck

	if err := activateWebhook(ctx, httpClient, hook.URL, authToken); err != nil {
		return "", err
	}

	for {
		_, data, err := conn.Read(wsCtx)
		if err != nil {
			if wsCtx.Err() != nil {
				if ctx.Err() != nil {
					return "", ctx.Err()
				}
				return "", fmt.Errorf("timed out waiting for reply on issue #%d", issueNum)
			}
			return "", fmt.Errorf("reading from webhook relay: %w", err)
		}

		var env wsEnvelope
		if err := json.Unmarshal(data, &env); err != nil {
			continue // skip malformed messages
		}

		var ev webhookEvent
		if err := json.Unmarshal(env.Body, &ev); err != nil {
			continue
		}

		// Ack every message to keep the relay happy.
		_ = conn.Write(wsCtx, websocket.MessageText, ackJSON)

		if ev.Action != "created" {
			continue
		}
		if ev.Issue.Number != issueNum {
			continue
		}
		if ev.Comment.ID <= afterCommentID {
			continue
		}
		if isAgentWebhookComment(ev, identity) {
			continue
		}

		// defer conn.CloseNow() handles cleanup
		return ev.Comment.Body, nil
	}
}
