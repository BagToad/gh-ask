package httpmock

import (
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRequest(method, path string) *http.Request {
	return &http.Request{
		Method: method,
		URL:    &url.URL{Path: path},
	}
}

func TestRegistry(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(r *Registry)
		request    *http.Request
		wantStatus int
		wantBody   string
		wantErr    bool
	}{
		{
			name: "REST stub matches and returns JSON",
			setup: func(r *Registry) {
				r.Register(
					REST("GET", "repos/owner/repo"),
					JSONResponse(map[string]string{"full_name": "owner/repo"}),
				)
			},
			request:    newRequest("GET", "/repos/owner/repo"),
			wantStatus: http.StatusOK,
			wantBody:   `{"full_name":"owner/repo"}`,
		},
		{
			name: "multiple stubs match in order",
			setup: func(r *Registry) {
				r.Register(
					REST("GET", "first"),
					StatusStringResponse(200, "first-response"),
				)
				r.Register(
					REST("GET", "second"),
					StatusStringResponse(200, "second-response"),
				)
			},
			request:    newRequest("GET", "/first"),
			wantStatus: http.StatusOK,
			wantBody:   "first-response",
		},
		{
			name: "mismatched method returns error",
			setup: func(r *Registry) {
				r.Register(
					REST("POST", "resource"),
					StatusStringResponse(200, "ok"),
				)
			},
			request: newRequest("GET", "/resource"),
			wantErr: true,
		},
		{
			name: "mismatched path returns error",
			setup: func(r *Registry) {
				r.Register(
					REST("GET", "expected"),
					StatusStringResponse(200, "ok"),
				)
			},
			request: newRequest("GET", "/other"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := &Registry{}
			tt.setup(reg)

			resp, err := reg.RoundTrip(tt.request)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			assert.Equal(t, tt.wantBody, string(body))
		})
	}
}

func TestRegistry_MultipleStubsMatchInOrder(t *testing.T) {
	reg := &Registry{}
	reg.Register(REST("GET", "items"), StatusStringResponse(200, "first"))
	reg.Register(REST("GET", "items"), StatusStringResponse(200, "second"))

	resp1, err := reg.RoundTrip(newRequest("GET", "/items"))
	require.NoError(t, err)
	b1, _ := io.ReadAll(resp1.Body)
	assert.Equal(t, "first", string(b1))

	resp2, err := reg.RoundTrip(newRequest("GET", "/items"))
	require.NoError(t, err)
	b2, _ := io.ReadAll(resp2.Body)
	assert.Equal(t, "second", string(b2))

	reg.Verify(t)
}

func TestRegistry_VerifyFailsOnUnmatchedStub(t *testing.T) {
	reg := &Registry{}
	reg.Register(REST("GET", "unused"), StatusStringResponse(200, "nope"))

	fake := &testing.T{}
	reg.Verify(fake)
	assert.True(t, fake.Failed(), "Verify should report failure for unmatched stubs")
}
