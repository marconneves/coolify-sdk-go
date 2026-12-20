package client

import (
	"context"
	"net/http"
	"strconv"
)

type responseKey struct{}

// ResponseInfo receives the status and headers of the last response of a
// call made with the context returned by CaptureResponse.
type ResponseInfo struct {
	StatusCode int
	Header     http.Header
}

// CaptureResponse returns a context that records the status and headers of
// the responses of the calls made with it. Use it to read the total of a
// paginated list:
//
//	ctx, info := client.CaptureResponse(ctx)
//	apps, err := sdk.Application.ListWithParams(ctx, &application.ListParams{Page: coolify.Ptr(1)})
//	total, _ := info.TotalCount()
func CaptureResponse(ctx context.Context) (context.Context, *ResponseInfo) {
	info := &ResponseInfo{}
	return context.WithValue(ctx, responseKey{}, info), info
}

func captureResponse(ctx context.Context, resp *http.Response) {
	if info, ok := ctx.Value(responseKey{}).(*ResponseInfo); ok {
		info.StatusCode = resp.StatusCode
		info.Header = resp.Header.Clone()
	}
}

// TotalCount returns the X-Total-Count header sent by paginated lists
// (page/per_page, Coolify 4.8+).
func (r *ResponseInfo) TotalCount() (int, bool) {
	if r == nil || r.Header == nil {
		return 0, false
	}
	v := r.Header.Get("X-Total-Count")
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	return n, err == nil
}
