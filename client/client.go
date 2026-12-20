package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client is the low level HTTP client used by every resource of the SDK.
type Client struct {
	hostname   string
	apiToken   string
	httpClient *http.Client
}

// NewClient creates a client for the Coolify instance at hostname
// (e.g. "https://coolify.example.com") authenticated with apiToken.
func NewClient(hostname string, apiToken string) *Client {
	return NewClientWithHTTPClient(hostname, apiToken, &http.Client{})
}

// NewClientWithHTTPClient is like NewClient but lets the caller provide the
// underlying *http.Client (timeouts, transports, proxies, tests...).
func NewClientWithHTTPClient(hostname string, apiToken string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{
		hostname:   strings.TrimRight(hostname, "/"),
		apiToken:   apiToken,
		httpClient: httpClient,
	}
}

// maxErrorBody caps how much of an error response body is kept in an APIError.
const maxErrorBody = 64 << 10

// APIError is returned for every response outside the 2xx range. It keeps the
// HTTP status and the raw response body so the real reason of a failure is
// never lost (Coolify answers 400 for an invalid token but also for an empty
// or malformed JSON body, 422 for validation errors, 404, 405, 409...).
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	// Body is the raw response body (truncated to 64 KiB).
	Body []byte
	// Message is the "message" field of a JSON error body, when present.
	Message string
	// Detail is the "error" field of a JSON error body, when present.
	Detail string
	// Errors holds field validation errors ("errors" field), when present.
	Errors map[string][]string
}

func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "coolify: %s %s returned %d %s", e.Method, e.Path, e.StatusCode, http.StatusText(e.StatusCode))
	body := strings.TrimSpace(string(e.Body))
	if body != "" {
		b.WriteString(": ")
		b.WriteString(body)
	}
	return b.String()
}

// IsStatus reports whether err is (or wraps) an *APIError with the given status.
func IsStatus(err error, status int) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == status
}

// IsNotFound reports whether err is (or wraps) a 404 *APIError.
func IsNotFound(err error) bool { return IsStatus(err, http.StatusNotFound) }

// IsUnauthorized reports whether err is (or wraps) a 401 *APIError.
func IsUnauthorized(err error) bool { return IsStatus(err, http.StatusUnauthorized) }

// StatusCode returns the HTTP status of err when it is (or wraps) an
// *APIError, or 0 otherwise.
func StatusCode(err error) int {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}

func newAPIError(resp *http.Response, method, path string) *APIError {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Method:     method,
		Path:       path,
		Body:       raw,
	}

	var parsed struct {
		Message string          `json:"message"`
		Error   json.RawMessage `json:"error"`
		Errors  json.RawMessage `json:"errors"`
	}
	if json.Unmarshal(raw, &parsed) == nil {
		apiErr.Message = parsed.Message
		var detail string
		if json.Unmarshal(parsed.Error, &detail) == nil {
			apiErr.Detail = detail
		} else if len(parsed.Error) > 0 {
			apiErr.Detail = string(parsed.Error)
		}
		var fieldErrors map[string][]string
		if json.Unmarshal(parsed.Errors, &fieldErrors) == nil {
			apiErr.Errors = fieldErrors
		}
	}
	return apiErr
}

// HttpRequest performs an HTTP request.
//
// Deprecated: Use HttpRequestWithContext or Do instead.
func (client *Client) HttpRequest(path, method string, body ...bytes.Buffer) (closer io.ReadCloser, err error) {
	return client.HttpRequestWithContext(context.Background(), path, method, body...)
}

// HttpRequestWithContext performs an HTTP request against /api/v1/<path>.
// On a 2xx response the caller owns (and must close) the returned body. Any
// other status returns an *APIError carrying the status and response body.
func (client *Client) HttpRequestWithContext(ctx context.Context, path, method string, body ...bytes.Buffer) (closer io.ReadCloser, err error) {
	var reader io.Reader
	if len(body) > 0 && body[0].Len() > 0 {
		reader = &body[0]
	}
	return client.send(ctx, method, path, reader, "application/json")
}

func (client *Client) send(ctx context.Context, method, path string, body io.Reader, contentType string) (io.ReadCloser, error) {
	fullURL := client.requestPath(path)

	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return nil, fmt.Errorf("coolify: failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+client.apiToken)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("coolify: %s %s failed: %w", method, req.URL.Path, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer resp.Body.Close()
		return nil, newAPIError(resp, method, req.URL.Path)
	}

	return resp.Body, nil
}

// Do sends a JSON request to /api/v1/<path> and decodes a JSON response.
//
// query may be nil. in, when non-nil, is encoded as the JSON request body.
// out, when non-nil, receives the decoded response body; an empty body leaves
// it untouched. Non-2xx responses return an *APIError.
func (client *Client) Do(ctx context.Context, method, path string, query url.Values, in any, out any) error {
	if len(query) > 0 {
		path = path + "?" + query.Encode()
	}

	var body io.Reader
	if in != nil {
		buf, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("coolify: failed to encode request body: %w", err)
		}
		body = bytes.NewReader(buf)
	}

	respBody, err := client.send(ctx, method, path, body, "application/json")
	if err != nil {
		return err
	}
	return decodeInto(respBody, out)
}

// DoRaw sends a request with an arbitrary body and content type (e.g. a
// multipart upload) and decodes a JSON response into out.
func (client *Client) DoRaw(ctx context.Context, method, path string, body io.Reader, contentType string, out any) error {
	respBody, err := client.send(ctx, method, path, body, contentType)
	if err != nil {
		return err
	}
	return decodeInto(respBody, out)
}

func decodeInto(body io.ReadCloser, out any) error {
	defer body.Close()
	if out == nil {
		_, _ = io.Copy(io.Discard, body)
		return nil
	}
	raw, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("coolify: failed to read response body: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if s, ok := out.(*string); ok && !json.Valid(raw) {
		*s = string(raw)
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("coolify: failed to decode response body: %w", err)
	}
	return nil
}

func (c *Client) requestPath(path string) string {
	return c.hostname + "/api/v1/" + strings.TrimLeft(path, "/")
}

// DecodeResponse decodes a JSON body into target and closes the body.
func DecodeResponse[T any](body io.ReadCloser, target *T) (*T, error) {
	defer body.Close()
	err := json.NewDecoder(body).Decode(target)
	if err != nil {
		return nil, err
	}

	return target, nil
}

// EncodeRequest encodes target as JSON.
func EncodeRequest[T any](target *T) (*bytes.Buffer, error) {
	buf := &bytes.Buffer{}

	err := json.NewEncoder(buf).Encode(target)
	if err != nil {
		return nil, err
	}

	return buf, nil
}

// IsEmptyJSONObject reports whether v is nil or encodes to an empty JSON
// object ("{}"), i.e. a PATCH body with nothing to change. Coolify rejects
// such bodies with 400 "Empty JSON.".
func IsEmptyJSONObject(v any) (bool, error) {
	if v == nil {
		return true, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return false, err
	}
	trimmed := bytes.TrimSpace(raw)
	return bytes.Equal(trimmed, []byte("{}")) || bytes.Equal(trimmed, []byte("null")), nil
}
