package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func flaky(t *testing.T, failures int, status int) (*httptest.Server, *int) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if b, _ := io.ReadAll(r.Body); r.Method == "PUT" && string(b) != `{"a":1}` {
			t.Errorf("retried body = %q", b)
		}
		if hits <= failures {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(status)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

var fast = WithRetryPolicy(RetryPolicy{MaxRetries: 3, MinWait: time.Millisecond, MaxWait: 5 * time.Millisecond})

func TestRetryIdempotentOn503(t *testing.T) {
	srv, hits := flaky(t, 2, 503)
	if err := New(srv.URL, "t", fast).Do(context.Background(), "PUT", "x", nil, map[string]int{"a": 1}, nil); err != nil {
		t.Fatal(err)
	}
	if *hits != 3 {
		t.Fatalf("hits = %d, want 3", *hits)
	}
}

func TestNoRetryForPOSTOn503(t *testing.T) {
	srv, hits := flaky(t, 1, 503)
	err := New(srv.URL, "t", fast).Do(context.Background(), "POST", "applications/x/start", nil, nil, nil)
	if StatusCode(err) != 503 || *hits != 1 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestRetry429ForAnyMethod(t *testing.T) {
	srv, hits := flaky(t, 1, 429)
	if err := New(srv.URL, "t", fast).Do(context.Background(), "PATCH", "x", nil, map[string]int{"a": 1}, nil); err != nil || *hits != 2 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestRetryGivesUp(t *testing.T) {
	srv, hits := flaky(t, 10, 502)
	err := New(srv.URL, "t", fast).Do(context.Background(), "GET", "x", nil, nil, nil)
	if StatusCode(err) != 502 || *hits != 4 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestRetryDisabled(t *testing.T) {
	srv, hits := flaky(t, 1, 503)
	err := New(srv.URL, "t", WithRetryPolicy(RetryPolicy{})).Do(context.Background(), "GET", "x", nil, nil, nil)
	if StatusCode(err) != 503 || *hits != 1 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestNoRetryOn4xx(t *testing.T) {
	srv, hits := flaky(t, 1, 404)
	if err := New(srv.URL, "t", fast).Do(context.Background(), "GET", "x", nil, nil, nil); !IsNotFound(err) || *hits != 1 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestHookAndUserAgent(t *testing.T) {
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		w.Header().Set("X-Total-Count", "42")
		_, _ = io.WriteString(w, "[]")
	}))
	defer srv.Close()

	var events []RequestEvent
	c := New(srv.URL, "secret", WithRequestHook(func(_ context.Context, e RequestEvent) { events = append(events, e) }))
	ctx, info := CaptureResponse(context.Background())
	var out []any
	if err := c.Do(ctx, "GET", "applications", nil, nil, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ua, "coolify-sdk-go/") {
		t.Errorf("user-agent = %q", ua)
	}
	if len(events) != 1 || events[0].StatusCode != 200 || events[0].Path != "/api/v1/applications" || events[0].Attempt != 1 {
		t.Errorf("events = %+v", events)
	}
	if n, ok := info.TotalCount(); !ok || n != 42 {
		t.Errorf("total = %d %v", n, ok)
	}
	if _, ok := (&ResponseInfo{}).TotalCount(); ok {
		t.Error("empty info must not have a total")
	}
}

func TestContextCancelStopsRetries(t *testing.T) {
	hits := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*hits++
		w.WriteHeader(503)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	c := New(srv.URL, "t", WithRetryPolicy(RetryPolicy{MaxRetries: 100, MinWait: 20 * time.Millisecond, MaxWait: 20 * time.Millisecond}))
	if err := c.Do(ctx, "GET", "x", nil, nil, nil); err == nil {
		t.Fatal("expected error")
	}
	if *hits > 5 {
		t.Fatalf("kept retrying after cancel: %d", *hits)
	}
}
