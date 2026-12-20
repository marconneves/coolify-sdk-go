package coolify_sdk

import (
	"context"
	"errors"

	client "github.com/marconneves/coolify-sdk-go/client"
)

// ApiInstance provides the instance-wide endpoints (API toggle, MCP, version,
// settings, audit events, resources, vulnerabilities, DNS zones).
type ApiInstance struct {
	client *client.Client
}

// EnableApiResponse is the message returned by the API toggle endpoints.
type EnableApiResponse struct {
	Message string `json:"message"`
}

// ErrEnableAPIRemoved is returned by Enable: the endpoint no longer exists.
var ErrEnableAPIRemoved = errors.New("coolify: the API cannot be enabled through the API any more (GET /enable was removed); enable it in the Coolify UI under Settings > Advanced")

// Enable used to call GET /api/v1/enable.
//
// Deprecated: the endpoint was removed from Coolify; this always returns
// ErrEnableAPIRemoved without sending a request.
func (a *ApiInstance) Enable() (*string, error) {
	return nil, ErrEnableAPIRemoved
}

// Disable disables the API of the instance (root token only). It returns
// "success" when the API acknowledged it.
//
// POST /api/v1/disable
func (a *ApiInstance) Disable() (*string, error) {
	return a.DisableWithContext(context.Background())
}

// DisableWithContext disables the API of the instance (root token only).
//
// POST /api/v1/disable
func (a *ApiInstance) DisableWithContext(ctx context.Context) (*string, error) {
	response := &EnableApiResponse{}
	if err := a.client.Do(ctx, "POST", "disable", nil, nil, response); err != nil {
		return nil, err
	}
	result := "failure"
	if response.Message == "API disabled." {
		result = "success"
	}
	return &result, nil
}
