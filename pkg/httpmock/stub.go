package httpmock

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// Matcher decides whether a stub should handle a given request.
type Matcher func(req *http.Request) bool

// Responder produces an HTTP response for a matched request.
type Responder func(req *http.Request) (*http.Response, error)

// Stub pairs a Matcher with a Responder and tracks whether it was used.
type Stub struct {
	Matcher   Matcher
	Responder Responder
	matched   bool
}

// REST returns a Matcher that matches on HTTP method (case-insensitive)
// and a URL path equal to "/"+path.
func REST(method, path string) Matcher {
	return func(req *http.Request) bool {
		if !strings.EqualFold(req.Method, method) {
			return false
		}
		return req.URL.Path == "/"+path
	}
}

// JSONResponse returns a Responder that marshals body to JSON and returns
// an HTTP 200 response.
func JSONResponse(body interface{}) Responder {
	return func(req *http.Request) (*http.Response, error) {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(b)),
		}, nil
	}
}

// StatusStringResponse returns a Responder that produces a response with the
// given status code and plain-text body.
func StatusStringResponse(status int, body string) Responder {
	return func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	}
}
