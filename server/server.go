package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/marconneves/coolify-sdk-go/client"
)

// ServerInstance provides methods to interact with server resources.
type ServerInstance struct {
	client *client.Client
}

// NewServer creates a ServerInstance.
func NewServer(client *client.Client) *ServerInstance {
	return &ServerInstance{client: client}
}

// Proxy is the proxy configuration of a server.
type Proxy struct {
	ForceStop bool   `json:"force_stop"`
	Status    string `json:"status"`
	Type      string `json:"type"`
}

func serverPath(uuid string, rest ...string) string {
	p := "servers/" + url.PathEscape(uuid)
	for _, r := range rest {
		p += "/" + r
	}
	return p
}

// normalizeServerJSON drops "proxy": [] (an empty PHP array sent instead of
// an object) so that it can be decoded into *Proxy.
func normalizeServerJSON(raw json.RawMessage) (json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	if p, ok := obj["proxy"]; ok {
		var arr []any
		if json.Unmarshal(p, &arr) == nil {
			delete(obj, "proxy")
		}
	}
	return json.Marshal(obj)
}

// DecodeServerResponse decodes a server JSON body, tolerating "proxy": [].
func (t *ServerInstance) DecodeServerResponse(body io.ReadCloser) (*Server, error) {
	defer body.Close()

	data, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	return decodeServer(data)
}

func decodeServer(data []byte) (*Server, error) {
	adjusted, err := normalizeServerJSON(data)
	if err != nil {
		return nil, err
	}
	var server Server
	if err := json.Unmarshal(adjusted, &server); err != nil {
		return nil, err
	}
	return &server, nil
}

// List lists all servers.
//
// GET /api/v1/servers
func (t *ServerInstance) List() (*[]Server, error) {
	return t.ListWithContext(context.Background())
}

// ListWithContext lists all servers.
//
// GET /api/v1/servers
func (t *ServerInstance) ListWithContext(ctx context.Context) (*[]Server, error) {
	var raws []json.RawMessage
	if err := t.client.Do(ctx, "GET", "servers", nil, nil, &raws); err != nil {
		return nil, err
	}
	servers := make([]Server, 0, len(raws))
	for _, raw := range raws {
		s, err := decodeServer(raw)
		if err != nil {
			return nil, fmt.Errorf("failed to decode server: %w", err)
		}
		servers = append(servers, *s)
	}
	return &servers, nil
}

// Get gets a server by UUID.
//
// GET /api/v1/servers/{uuid}
func (t *ServerInstance) Get(uuid string) (*Server, error) {
	return t.GetWithContext(context.Background(), uuid)
}

// GetWithContext gets a server by UUID.
//
// GET /api/v1/servers/{uuid}
func (t *ServerInstance) GetWithContext(ctx context.Context, uuid string) (*Server, error) {
	if uuid == "" {
		return nil, errors.New("uuid is required")
	}

	var raw json.RawMessage
	if err := t.client.Do(ctx, "GET", serverPath(uuid), nil, nil, &raw); err != nil {
		return nil, err
	}
	return decodeServer(raw)
}

// CreateServerResponse is the response of Create.
type CreateServerResponse struct {
	UUID string `json:"uuid"`
}

// Create creates a server and returns its UUID.
//
// POST /api/v1/servers
func (t *ServerInstance) Create(server *CreateServerDTO) (*string, error) {
	return t.CreateWithContext(context.Background(), server)
}

// CreateWithContext creates a server and returns its UUID.
//
// POST /api/v1/servers
func (t *ServerInstance) CreateWithContext(ctx context.Context, server *CreateServerDTO) (*string, error) {
	response := &CreateServerResponse{}
	if err := t.client.Do(ctx, "POST", "servers", nil, server, response); err != nil {
		return nil, err
	}
	return &response.UUID, nil
}

// DeleteServerOptions controls Delete.
type DeleteServerOptions struct {
	// Force deletes the server even when it still has resources.
	Force *bool
	// DeleteFromProvider also deletes the machine at the cloud provider.
	DeleteFromProvider *bool
	// RemoveSSHKey removes the SSH key from the cloud provider.
	RemoveSSHKey *bool
	// RemoveResourcesFromServer stops and removes the resources from the server.
	RemoveResourcesFromServer *bool
}

// Delete deletes a server.
//
// DELETE /api/v1/servers/{uuid}
func (t *ServerInstance) Delete(uuid string) error {
	return t.DeleteWithContext(context.Background(), uuid, nil)
}

// DeleteWithContext deletes a server.
//
// DELETE /api/v1/servers/{uuid}
func (t *ServerInstance) DeleteWithContext(ctx context.Context, uuid string, opts *DeleteServerOptions) error {
	if uuid == "" {
		return errors.New("uuid is required")
	}
	q := url.Values{}
	if opts != nil {
		for key, v := range map[string]*bool{
			"force":                        opts.Force,
			"delete_from_provider":         opts.DeleteFromProvider,
			"remove_ssh_key":               opts.RemoveSSHKey,
			"remove_resources_from_server": opts.RemoveResourcesFromServer,
		} {
			if v != nil {
				q.Set(key, fmt.Sprintf("%t", *v))
			}
		}
	}
	return t.client.Do(ctx, "DELETE", serverPath(uuid), q, nil, nil)
}

// Update updates a server. An update with no field set is a no-op.
//
// PATCH /api/v1/servers/{uuid}
func (t *ServerInstance) Update(uuid string, server *UpdateServerDTO) error {
	return t.UpdateWithContext(context.Background(), uuid, server)
}

// UpdateWithContext updates a server. An update with no field set is a no-op.
//
// PATCH /api/v1/servers/{uuid}
func (t *ServerInstance) UpdateWithContext(ctx context.Context, uuid string, server *UpdateServerDTO) error {
	if uuid == "" {
		return errors.New("uuid is required")
	}
	empty, err := client.IsEmptyJSONObject(server)
	if err != nil {
		return err
	}
	if empty {
		return nil
	}
	return t.client.Do(ctx, "PATCH", serverPath(uuid), nil, server, nil)
}

// Resource is a resource (application, database, service) running on a server.
type Resource struct {
	Id        int       `json:"id"`
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Status    string    `json:"status"`
}

// Resources lists the resources of a server.
//
// GET /api/v1/servers/{uuid}/resources
func (t *ServerInstance) Resources(uuid string) (*[]Resource, error) {
	return t.ResourcesWithContext(context.Background(), uuid)
}

// ResourcesWithContext lists the resources of a server.
//
// GET /api/v1/servers/{uuid}/resources
func (t *ServerInstance) ResourcesWithContext(ctx context.Context, uuid string) (*[]Resource, error) {
	if uuid == "" {
		return nil, errors.New("uuid is required")
	}
	res := &[]Resource{}
	if err := t.client.Do(ctx, "GET", serverPath(uuid, "resources"), nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// Domain groups the domains served by one IP of a server.
type Domain struct {
	// Deprecated: the API does not return an id; see IP.
	Id      int      `json:"id"`
	IP      string   `json:"ip"`
	Domains []string `json:"domains"`
}

// Domains lists the domains of a server.
//
// GET /api/v1/servers/{uuid}/domains
func (t *ServerInstance) Domains(uuid string) (*[]Domain, error) {
	return t.DomainsWithContext(context.Background(), uuid)
}

// DomainsWithContext lists the domains of a server.
//
// GET /api/v1/servers/{uuid}/domains
func (t *ServerInstance) DomainsWithContext(ctx context.Context, uuid string) (*[]Domain, error) {
	if uuid == "" {
		return nil, errors.New("uuid is required")
	}
	res := &[]Domain{}
	if err := t.client.Do(ctx, "GET", serverPath(uuid, "domains"), nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// Validate starts the validation of a server.
//
// POST /api/v1/servers/{uuid}/validate
func (t *ServerInstance) Validate(uuid string) error {
	return t.ValidateWithContext(context.Background(), uuid)
}

// ValidateWithContext starts the validation of a server.
//
// POST /api/v1/servers/{uuid}/validate
func (t *ServerInstance) ValidateWithContext(ctx context.Context, uuid string) error {
	if uuid == "" {
		return errors.New("uuid is required")
	}
	return t.client.Do(ctx, "POST", serverPath(uuid, "validate"), nil, nil, nil)
}
