package comm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bagtoad/gh-ask/pkg/httpmock"
	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestComm(reg *httpmock.Registry, identity Identity) *GitHubComm {
	httpClient := &http.Client{Transport: reg}
	return NewGitHubComm(httpClient, "test-token", "", "testowner", "testrepo", identity)
}

func markerIdentity() Identity {
	return Identity{Mode: "marker"}
}

func botIdentity() Identity {
	return Identity{
		Mode:     "bot",
		BotLogin: "my-bot",
		Mention:  "human-user",
	}
}

func TestCreateIssue(t *testing.T) {
	reg := &httpmock.Registry{}
	reg.Register(
		httpmock.REST("POST", "repos/testowner/testrepo/issues"),
		func(req *http.Request) (*http.Response, error) {
			var body map[string]interface{}
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			assert.Equal(t, "test issue", body["title"])
			assert.Equal(t, "test body", body["body"])
			assert.Equal(t, []interface{}{"gh-ask"}, body["labels"])

			return httpmock.JSONResponse(map[string]interface{}{
				"number":     42,
				"title":      "test issue",
				"state":      "open",
				"html_url":   "https://github.com/testowner/testrepo/issues/42",
				"updated_at": "2024-01-01T00:00:00Z",
			})(req)
		},
	)

	gc := newTestComm(reg, markerIdentity())
	issue, err := gc.CreateIssue(context.Background(), "test issue", "test body")
	require.NoError(t, err)
	assert.Equal(t, 42, issue.Number)
	assert.Equal(t, "test issue", issue.Title)
	assert.Equal(t, "open", issue.State)
	assert.Equal(t, "https://github.com/testowner/testrepo/issues/42", issue.URL)
	reg.Verify(t)
}

func TestPostComment_MarkerMode(t *testing.T) {
	reg := &httpmock.Registry{}
	reg.Register(
		httpmock.REST("POST", "repos/testowner/testrepo/issues/1/comments"),
		func(req *http.Request) (*http.Response, error) {
			var body map[string]interface{}
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			assert.Contains(t, body["body"], defaultMarker)

			return httpmock.JSONResponse(map[string]interface{}{
				"id":   int64(100),
				"body": body["body"],
			})(req)
		},
	)

	gc := newTestComm(reg, markerIdentity())
	commentID, err := gc.PostComment(context.Background(), 1, "hello world")
	require.NoError(t, err)
	assert.Equal(t, int64(100), commentID)
	reg.Verify(t)
}

func TestPostComment_BotMode(t *testing.T) {
	reg := &httpmock.Registry{}
	reg.Register(
		httpmock.REST("POST", "repos/testowner/testrepo/issues/1/comments"),
		func(req *http.Request) (*http.Response, error) {
			var body map[string]interface{}
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			assert.Contains(t, body["body"], "@human-user")

			return httpmock.JSONResponse(map[string]interface{}{
				"id":   int64(200),
				"body": body["body"],
			})(req)
		},
	)

	gc := newTestComm(reg, botIdentity())
	commentID, err := gc.PostComment(context.Background(), 1, "hello world")
	require.NoError(t, err)
	assert.Equal(t, int64(200), commentID)
	reg.Verify(t)
}

func TestListOpenIssues(t *testing.T) {
	reg := &httpmock.Registry{}
	reg.Register(
		httpmock.REST("GET", "repos/testowner/testrepo/issues"),
		httpmock.JSONResponse([]map[string]interface{}{
			{
				"number":     1,
				"title":      "First issue",
				"state":      "open",
				"html_url":   "https://github.com/testowner/testrepo/issues/1",
				"updated_at": "2024-01-01T00:00:00Z",
			},
			{
				"number":     2,
				"title":      "Second issue",
				"state":      "open",
				"html_url":   "https://github.com/testowner/testrepo/issues/2",
				"updated_at": "2024-02-01T00:00:00Z",
			},
		}),
	)

	gc := newTestComm(reg, markerIdentity())
	issues, err := gc.ListOpenIssues(context.Background())
	require.NoError(t, err)
	require.Len(t, issues, 2)
	assert.Equal(t, 1, issues[0].Number)
	assert.Equal(t, "First issue", issues[0].Title)
	assert.Equal(t, "open", issues[0].State)
	assert.Equal(t, 2, issues[1].Number)
	assert.Equal(t, "Second issue", issues[1].Title)
	reg.Verify(t)
}

func TestCloseIssue(t *testing.T) {
	reg := &httpmock.Registry{}
	reg.Register(
		httpmock.REST("PATCH", "repos/testowner/testrepo/issues/1"),
		func(req *http.Request) (*http.Response, error) {
			var body map[string]interface{}
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			assert.Equal(t, "closed", body["state"])

			return httpmock.JSONResponse(map[string]interface{}{
				"number": 1,
				"state":  "closed",
			})(req)
		},
	)

	gc := newTestComm(reg, markerIdentity())
	err := gc.CloseIssue(context.Background(), 1)
	require.NoError(t, err)
	reg.Verify(t)
}

func TestSplitRepo(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		owner   string
		repo    string
		wantErr bool
	}{
		{name: "valid", input: "owner/repo", owner: "owner", repo: "repo", wantErr: false},
		{name: "no slash", input: "invalid", wantErr: true},
		{name: "too many slashes", input: "a/b/c", wantErr: true},
		{name: "empty owner", input: "/repo", wantErr: true},
		{name: "empty repo", input: "owner/", wantErr: true},
		{name: "empty string", input: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, err := SplitRepo(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.owner, owner)
			assert.Equal(t, tt.repo, repo)
		})
	}
}

// --- isAgentWebhookComment unit tests ---

func TestIsAgentWebhookComment_MarkerMode(t *testing.T) {
	id := Identity{Mode: "marker", Marker: defaultMarker}
	agentEv := webhookEvent{}
	agentEv.Comment.Body = defaultMarker + "\nagent response"
	agentEv.Comment.User.Login = "someone"
	assert.True(t, isAgentWebhookComment(agentEv, id))

	userEv := webhookEvent{}
	userEv.Comment.Body = "user reply"
	userEv.Comment.User.Login = "someone"
	assert.False(t, isAgentWebhookComment(userEv, id))
}

func TestIsAgentWebhookComment_BotMode(t *testing.T) {
	id := Identity{Mode: "bot", BotLogin: "my-bot"}
	botEv := webhookEvent{}
	botEv.Comment.Body = "bot response"
	botEv.Comment.User.Login = "my-bot"
	assert.True(t, isAgentWebhookComment(botEv, id))

	userEv := webhookEvent{}
	userEv.Comment.Body = "human reply"
	userEv.Comment.User.Login = "human-user"
	assert.False(t, isAgentWebhookComment(userEv, id))
}

// --- WebSocket-based WaitForReply integration tests ---

// webhookTestServer creates an httptest.Server that simulates the GitHub
// webhook create/activate/delete endpoints plus a WebSocket relay.
// sendEvents is called in a goroutine after the webhook is activated (PATCH);
// it should write events to the connection and then block until the client disconnects.
func webhookTestServer(t *testing.T, sendEvents func(conn *websocket.Conn)) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	var srv *httptest.Server
	activated := make(chan struct{})
	var wsConn *websocket.Conn

	mux.HandleFunc("/repos/testowner/testrepo/hooks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "bad method", http.StatusMethodNotAllowed)
			return
		}
		hookURL := srv.URL + "/repos/testowner/testrepo/hooks/1"
		wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(hookResponse{ID: 1, URL: hookURL, WsURL: wsURL})
	})

	mux.HandleFunc("/repos/testowner/testrepo/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{}`))
			// Signal that the webhook is active, so events can be sent.
			select {
			case <-activated:
			default:
				close(activated)
			}
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "bad method", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Logf("ws accept error: %v", err)
			return
		}
		wsConn = conn
		defer conn.CloseNow()
		// Wait until the webhook is activated before sending events.
		<-activated
		sendEvents(conn)
	})

	srv = httptest.NewServer(mux)
	t.Cleanup(func() {
		srv.Close()
		if wsConn != nil {
			wsConn.CloseNow()
		}
	})
	return srv
}

func TestWaitForReply_MarkerMode(t *testing.T) {
	ev := webhookEvent{}
	ev.Action = "created"
	ev.Issue.Number = 1
	ev.Comment.ID = 51
	ev.Comment.Body = "user reply"
	ev.Comment.User.Login = "someone"

	srv := webhookTestServer(t, func(conn *websocket.Conn) {
		body, _ := json.Marshal(ev)
		env := wsEnvelope{Header: http.Header{}, Body: body}
		data, _ := json.Marshal(env)
		conn.Write(context.Background(), websocket.MessageText, data)
		// Read ack, then block until client disconnects
		conn.Read(context.Background())
		conn.Read(context.Background())
	})

	identity := markerIdentity()
	reply, err := waitForReplyViaWebhook(
		context.Background(), srv.Client(),
		srv.URL, "testowner", "testrepo", "test-token",
		1, 49, identity, 5*time.Second,
	)
	require.NoError(t, err)
	assert.Equal(t, "user reply", reply)
}

func TestWaitForReply_BotMode(t *testing.T) {
	// First event: the bot's own comment (should be skipped)
	botEv := webhookEvent{}
	botEv.Action = "created"
	botEv.Issue.Number = 1
	botEv.Comment.ID = 50
	botEv.Comment.Body = "bot response"
	botEv.Comment.User.Login = "my-bot"

	// Second event: the human's reply (should be returned)
	humanEv := webhookEvent{}
	humanEv.Action = "created"
	humanEv.Issue.Number = 1
	humanEv.Comment.ID = 51
	humanEv.Comment.Body = "human reply"
	humanEv.Comment.User.Login = "human-user"

	srv := webhookTestServer(t, func(conn *websocket.Conn) {
		ctx := context.Background()
		for _, ev := range []webhookEvent{botEv, humanEv} {
			body, _ := json.Marshal(ev)
			env := wsEnvelope{Header: http.Header{}, Body: body}
			data, _ := json.Marshal(env)
			conn.Write(ctx, websocket.MessageText, data)
			conn.Read(ctx) // read ack
		}
		// Block until client disconnects
		conn.Read(ctx)
	})

	identity := botIdentity()
	reply, err := waitForReplyViaWebhook(
		context.Background(), srv.Client(),
		srv.URL, "testowner", "testrepo", "test-token",
		1, 49, identity, 5*time.Second,
	)
	require.NoError(t, err)
	assert.Equal(t, "human reply", reply)
}

func TestWaitForReply_Timeout(t *testing.T) {
	// WebSocket sends no matching events — should time out
	srv := webhookTestServer(t, func(conn *websocket.Conn) {
		// Send an event for a different issue (won't match)
		ev := webhookEvent{}
		ev.Action = "created"
		ev.Issue.Number = 999
		ev.Comment.ID = 51
		ev.Comment.Body = "wrong issue"
		ev.Comment.User.Login = "someone"

		body, _ := json.Marshal(ev)
		env := wsEnvelope{Header: http.Header{}, Body: body}
		data, _ := json.Marshal(env)
		conn.Write(context.Background(), websocket.MessageText, data)
		// Hold the connection open until the client disconnects
		for {
			_, _, err := conn.Read(context.Background())
			if err != nil {
				return
			}
		}
	})

	identity := markerIdentity()
	_, err := waitForReplyViaWebhook(
		context.Background(), srv.Client(),
		srv.URL, "testowner", "testrepo", "test-token",
		1, 49, identity, 200*time.Millisecond,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "timed out")
}
