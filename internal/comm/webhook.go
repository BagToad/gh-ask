package comm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	gorillaWS "github.com/gorilla/websocket"
)

// wsEventReceived matches the format GitHub's webhook relay sends.
// Body is a base64-encoded JSON string containing the event payload.
type wsEventReceived struct {
	Header http.Header
	Body   string
}

// wsEventResponse is the ack sent back to the relay.
type wsEventResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

// webhookEvent represents an issue_comment event payload.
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

// hookResponse is the response from creating a CLI webhook.
type hookResponse struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	WsURL string `json:"ws_url"`
}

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

// dialWS connects to the webhook relay WebSocket using the same approach as gh-webhook.
func dialWS(wsURL, authToken string) (*gorillaWS.Conn, error) {
	h := make(http.Header)
	h.Set("Authorization", authToken)
	c, resp, err := gorillaWS.DefaultDialer.Dial(wsURL, h)
	if err != nil {
		if resp != nil {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("code: %d - body: %s - err: %w", resp.StatusCode, body, err)
		}
		return nil, err
	}
	return c, nil
}

func waitForReplyViaWebhook(
	ctx context.Context,
	_ *http.Client,
	apiBase, owner, repo, authToken string,
	issueNum int,
	afterCommentID int64,
	identity Identity,
	timeout time.Duration,
) (string, error) {
	if identity.Marker == "" {
		identity.Marker = defaultMarker
	}

	whClient := &http.Client{}

	hook, err := createWebhook(ctx, whClient, apiBase, owner, repo, authToken, []string{"issue_comment"})
	if err != nil {
		return "", fmt.Errorf("setting up webhook relay: %w", err)
	}
	defer deleteWebhook(context.Background(), whClient, hook.URL, authToken) //nolint:errcheck

	if hook.WsURL == "" {
		return "", fmt.Errorf("webhook relay: no ws_url returned (is this a GitHub.com repo?)")
	}

	activateFn := func() error {
		return activateWebhook(ctx, whClient, hook.URL, authToken)
	}

	deadlineTime := time.Now().Add(timeout)

	// Retry loop matching gh-webhook's reconnection pattern:
	// connect WebSocket first, then activate the hook.
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if time.Now().After(deadlineTime) {
				return "", fmt.Errorf("timed out waiting for reply on issue #%d", issueNum)
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			default:
			}
			time.Sleep(5 * time.Second)
		}

		reply, err := listenForReply(ctx, deadlineTime, hook.WsURL, authToken, activateFn, issueNum, afterCommentID, identity)
		if err != nil {
			if time.Now().After(deadlineTime) {
				return "", fmt.Errorf("timed out waiting for reply on issue #%d", issueNum)
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			default:
			}
			continue
		}
		return reply, nil
	}
	return "", fmt.Errorf("webhook relay connection failed after 3 attempts for issue #%d", issueNum)
}

func listenForReply(ctx context.Context, deadlineTime time.Time, wsURL, authToken string, activateFn func() error, issueNum int, afterCommentID int64, identity Identity) (string, error) {
	conn, err := dialWS(wsURL, authToken)
	if err != nil {
		return "", fmt.Errorf("connecting to webhook relay: %w", err)
	}
	defer conn.Close()

	// Activate the hook AFTER connecting (matching gh-webhook's flow).
	if err := activateFn(); err != nil {
		return "", err
	}

	// Gorilla's ReadJSON doesn't respect context, so set a read deadline.
	// that aligns with our timeout. The goroutine watches for context
	// cancellation to close the connection early.
	conn.SetReadDeadline(deadlineTime)

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-done:
		}
	}()

	for {
		var ev wsEventReceived
		if err := conn.ReadJSON(&ev); err != nil {
			if time.Now().After(deadlineTime) {
				return "", fmt.Errorf("timed out waiting for reply on issue #%d", issueNum)
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			default:
			}
			return "", err
		}

		// Decode the base64-encoded event body.
		bodyBytes, decErr := base64.StdEncoding.DecodeString(ev.Body)
		if decErr != nil {
			_ = conn.WriteJSON(&wsEventResponse{Status: 200, Header: make(http.Header), Body: []byte("OK")})
			continue
		}

		var event webhookEvent
		if err := json.Unmarshal(bodyBytes, &event); err != nil {
			_ = conn.WriteJSON(&wsEventResponse{Status: 200, Header: make(http.Header), Body: []byte("OK")})
			continue
		}

		// Ack every message.
		_ = conn.WriteJSON(&wsEventResponse{Status: 200, Header: make(http.Header), Body: []byte("OK")})

		if event.Action != "created" || event.Issue.Number != issueNum || event.Comment.ID <= afterCommentID {
			continue
		}
		if isAgentWebhookComment(event, identity) {
			continue
		}

		return event.Comment.Body, nil
	}
}
