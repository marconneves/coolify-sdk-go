package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAPIErrorKeepsStatusAndBody(t *testing.T) {
	cases := map[string]struct {
		status  int
		body    string
		message string
		detail  string
	}{
		"400 empty json": {
			status:  400,
			body:    `{"message":"Invalid request.","error":"Empty JSON."}`,
			message: "Invalid request.",
			detail:  "Empty JSON.",
		},
		"400 invalid token": {
			status:  400,
			body:    `{"message":"Invalid token.","docs":"https://coolify.io/docs/api-reference/authorization"}`,
			message: "Invalid token.",
		},
		"401":            {status: 401, body: `{"message":"Unauthenticated."}`, message: "Unauthenticated."},
		"404":            {status: 404, body: `{"message":"Application not found."}`, message: "Application not found."},
		"405":            {status: 405, body: `{"message":"This endpoint has changed to a POST request."}`, message: "This endpoint has changed to a POST request."},
		"500 plain text": {status: 500, body: "boom"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			c := NewClient(srv.URL, "token")
			err := c.Do(context.Background(), http.MethodPatch, "applications/abc", nil, map[string]any{"name": "x"}, nil)
			if err == nil {
				t.Fatal("expected error")
			}

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T", err)
			}
			if apiErr.StatusCode != tc.status {
				t.Errorf("status = %d, want %d", apiErr.StatusCode, tc.status)
			}
			if string(apiErr.Body) != tc.body {
				t.Errorf("body = %q, want %q", apiErr.Body, tc.body)
			}
			if apiErr.Message != tc.message {
				t.Errorf("message = %q, want %q", apiErr.Message, tc.message)
			}
			if apiErr.Detail != tc.detail {
				t.Errorf("detail = %q, want %q", apiErr.Detail, tc.detail)
			}
			if apiErr.Method != http.MethodPatch || apiErr.Path != "/api/v1/applications/abc" {
				t.Errorf("method/path = %s %s", apiErr.Method, apiErr.Path)
			}
			msg := err.Error()
			if !strings.Contains(msg, fmt.Sprint(tc.status)) || !strings.Contains(msg, tc.body) {
				t.Errorf("error string must carry status and body, got %q", msg)
			}
			if StatusCode(err) != tc.status {
				t.Errorf("StatusCode() = %d", StatusCode(err))
			}
			// Wrapped errors must still be inspectable.
			wrapped := fmt.Errorf("failed to update application: %w", err)
			if StatusCode(wrapped) != tc.status {
				t.Errorf("StatusCode(wrapped) = %d", StatusCode(wrapped))
			}
		})
	}
}

func TestAPIErrorValidationErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = io.WriteString(w, `{"message":"Validation failed.","errors":{"foo":["This field is not allowed."]}}`)
	}))
	defer srv.Close()

	err := NewClient(srv.URL, "t").Do(context.Background(), "PATCH", "applications/x", nil, map[string]int{"foo": 1}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}
	if got := apiErr.Errors["foo"]; len(got) != 1 || got[0] != "This field is not allowed." {
		t.Errorf("errors = %#v", apiErr.Errors)
	}
}

func TestHelpers(t *testing.T) {
	notFound := &APIError{StatusCode: 404}
	if !IsNotFound(notFound) || IsUnauthorized(notFound) {
		t.Error("IsNotFound/IsUnauthorized mismatch for 404")
	}
	if !IsUnauthorized(&APIError{StatusCode: 401}) {
		t.Error("IsUnauthorized false for 401")
	}
	if StatusCode(errors.New("plain")) != 0 {
		t.Error("StatusCode of plain error must be 0")
	}
}

func TestDoSendsRequest(t *testing.T) {
	var gotMethod, gotPath, gotQuery, gotAuth, gotCT, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		gotAuth, gotCT = r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(201)
		_, _ = io.WriteString(w, `{"uuid":"new"}`)
	}))
	defer srv.Close()

	var out struct {
		UUID string `json:"uuid"`
	}
	err := NewClient(srv.URL+"/", "tok").Do(context.Background(), "POST", "projects", url.Values{"a": {"1"}}, map[string]string{"name": "p"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != "POST" || gotPath != "/api/v1/projects" || gotQuery != "a=1" {
		t.Errorf("got %s %s?%s", gotMethod, gotPath, gotQuery)
	}
	if gotAuth != "Bearer tok" || gotCT != "application/json" {
		t.Errorf("headers auth=%q ct=%q", gotAuth, gotCT)
	}
	if gotBody != `{"name":"p"}` {
		t.Errorf("body = %q", gotBody)
	}
	if out.UUID != "new" {
		t.Errorf("uuid = %q", out.UUID)
	}
}

func TestDoWithoutBodyHasNoContentType(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ct := r.Header.Get("Content-Type"); ct != "" {
			t.Errorf("unexpected content-type %q", ct)
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()

	var out map[string]any
	if err := NewClient(srv.URL, "t").Do(context.Background(), "DELETE", "x", nil, nil, &out); err != nil {
		t.Fatal(err)
	}
}

func TestHttpRequestWithContextReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"message":"Invalid request.","error":"Empty JSON."}`)
	}))
	defer srv.Close()

	_, err := NewClient(srv.URL, "t").HttpRequestWithContext(context.Background(), "applications/x", "PATCH")
	if StatusCode(err) != 400 || !strings.Contains(err.Error(), "Empty JSON.") {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(err.Error(), "invalid token") {
		t.Fatal("400 must not be reported as invalid token")
	}
}

func TestDecodeStringFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "OK")
	}))
	defer srv.Close()

	var s string
	if err := NewClient(srv.URL, "t").Do(context.Background(), "GET", "health", nil, nil, &s); err != nil {
		t.Fatal(err)
	}
	if s != "OK" {
		t.Errorf("s = %q", s)
	}
}

func TestIsEmptyJSONObject(t *testing.T) {
	type dto struct {
		Name *string `json:"name,omitempty"`
	}
	name := "x"
	var nilDTO *dto
	cases := map[string]struct {
		in   any
		want bool
	}{
		"nil":        {nil, true},
		"typed nil":  {nilDTO, true},
		"empty":      {&dto{}, true},
		"with field": {&dto{Name: &name}, false},
	}
	for n, tc := range cases {
		got, err := IsEmptyJSONObject(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("%s: got %v, %v; want %v", n, got, err, tc.want)
		}
	}
}
