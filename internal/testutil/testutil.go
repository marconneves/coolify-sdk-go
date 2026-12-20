// Package testutil holds helpers shared by the SDK tests.
package testutil

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Expect describes the request a test expects and the response to send.
type Expect struct {
	Method string
	Path   string
	// Query, when non-nil, must match the request query exactly.
	Query map[string]string
	// Body, when non-empty, must be JSON-equal to the request body.
	Body string
	// AnyBody skips the body checks (e.g. multipart uploads).
	AnyBody bool
	// Status of the response (default 200).
	Status int
	// Response body.
	Response string
}

// Server starts an httptest server that checks every request against e and
// counts the hits.
func Server(t *testing.T, e Expect) (*httptest.Server, *int) {
	t.Helper()
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.Method != e.Method || r.URL.Path != e.Path {
			t.Errorf("got %s %s, want %s %s", r.Method, r.URL.Path, e.Method, e.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			t.Errorf("authorization = %q", got)
		}
		if e.Query != nil {
			q := r.URL.Query()
			if len(q) != len(e.Query) {
				t.Errorf("query = %v, want %v", q, e.Query)
			}
			for k, v := range e.Query {
				if q.Get(k) != v {
					t.Errorf("query %s = %q, want %q", k, q.Get(k), v)
				}
			}
		}
		body, _ := io.ReadAll(r.Body)
		if e.AnyBody {
			// not checked
		} else if e.Body != "" {
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("content-type = %q", r.Header.Get("Content-Type"))
			}
			if !JSONEqual(t, body, []byte(e.Body)) {
				t.Errorf("body = %s, want %s", body, e.Body)
			}
		} else if len(body) > 0 {
			t.Errorf("unexpected body %s", body)
		}
		status := e.Status
		if status == 0 {
			status = 200
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, e.Response)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

// JSONEqual reports whether a and b hold the same JSON value.
func JSONEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var va, vb any
	if err := json.Unmarshal(a, &va); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &vb); err != nil {
		t.Fatalf("invalid expected JSON %s: %v", b, err)
	}
	ja, _ := json.Marshal(va)
	jb, _ := json.Marshal(vb)
	return string(ja) == string(jb)
}

// SchemaSample returns the spec-shaped sample payload of a component schema
// (internal/codegen/testdata/schema_samples.json).
func SchemaSample(t *testing.T, schema string) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "codegen", "testdata", "schema_samples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	s, ok := all[schema]
	if !ok {
		t.Fatalf("no sample for schema %s", schema)
	}
	return string(s)
}

// Ptr returns a pointer to v.
func Ptr[T any](v T) *T { return &v }
