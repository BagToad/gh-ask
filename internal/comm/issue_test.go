package comm

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/bagtoad/gh-ask/pkg/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestComm(reg *httpmock.Registry, identity Identity) *GitHubComm {
	httpClient := &http.Client{Transport: reg}
	return NewGitHubComm(httpClient, "testowner", "testrepo", identity)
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

func TestWaitForReply_MarkerMode(t *testing.T) {
	reg := &httpmock.Registry{}

	// First poll: only the agent's own comment (has marker), no user reply yet.
	reg.Register(
		httpmock.REST("GET", "repos/testowner/testrepo/issues/1/comments"),
		httpmock.JSONResponse([]map[string]interface{}{
			{
				"id":   int64(50),
				"body": defaultMarker + "\nagent response",
				"user": map[string]interface{}{"login": "someone"},
			},
		}),
	)
	// Second poll: agent comment + new user reply.
	reg.Register(
		httpmock.REST("GET", "repos/testowner/testrepo/issues/1/comments"),
		httpmock.JSONResponse([]map[string]interface{}{
			{
				"id":   int64(50),
				"body": defaultMarker + "\nagent response",
				"user": map[string]interface{}{"login": "someone"},
			},
			{
				"id":   int64(51),
				"body": "user reply",
				"user": map[string]interface{}{"login": "someone"},
			},
		}),
	)

	gc := newTestComm(reg, markerIdentity())
	gc.pollInterval = 10 * time.Millisecond

	reply, err := gc.WaitForReply(context.Background(), 1, 49, 2*time.Second)
	require.NoError(t, err)
	assert.Equal(t, "user reply", reply)
	reg.Verify(t)
}

func TestWaitForReply_BotMode(t *testing.T) {
	reg := &httpmock.Registry{}

	// First poll: only the bot's comment, no user reply yet.
	reg.Register(
		httpmock.REST("GET", "repos/testowner/testrepo/issues/1/comments"),
		httpmock.JSONResponse([]map[string]interface{}{
			{
				"id":   int64(50),
				"body": "bot response",
				"user": map[string]interface{}{"login": "my-bot"},
			},
		}),
	)
	// Second poll: bot comment + new user reply.
	reg.Register(
		httpmock.REST("GET", "repos/testowner/testrepo/issues/1/comments"),
		httpmock.JSONResponse([]map[string]interface{}{
			{
				"id":   int64(50),
				"body": "bot response",
				"user": map[string]interface{}{"login": "my-bot"},
			},
			{
				"id":   int64(51),
				"body": "human reply",
				"user": map[string]interface{}{"login": "human-user"},
			},
		}),
	)

	gc := newTestComm(reg, botIdentity())
	gc.pollInterval = 10 * time.Millisecond

	reply, err := gc.WaitForReply(context.Background(), 1, 49, 2*time.Second)
	require.NoError(t, err)
	assert.Equal(t, "human reply", reply)
	reg.Verify(t)
}
