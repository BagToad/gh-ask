package httpmock

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
)

// Registry is an http.RoundTripper backed by an ordered list of stubs.
type Registry struct {
	mu    sync.Mutex
	stubs []*Stub
}

// Register adds a new stub to the registry.
func (r *Registry) Register(m Matcher, resp Responder) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stubs = append(r.stubs, &Stub{Matcher: m, Responder: resp})
}

// RoundTrip satisfies http.RoundTripper. It finds the first unmatched stub
// whose Matcher returns true, marks it matched, and delegates to its Responder.
// If no stub matches, an error is returned.
func (r *Registry) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, s := range r.stubs {
		if s.matched {
			continue
		}
		if s.Matcher(req) {
			s.matched = true
			return s.Responder(req)
		}
	}

	return nil, fmt.Errorf("no matching stub for %s %s", req.Method, req.URL.Path)
}

// Verify asserts that every registered stub was matched. Any unmatched stub
// causes the test to fail.
func (r *Registry) Verify(t testing.TB) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, s := range r.stubs {
		if !s.matched {
			t.Errorf("unmatched stub at index %d", i)
		}
	}
}
