package application

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/marconneves/coolify-sdk-go/client"
)

// ApplicationInstance provides methods to interact with application resources.
type ApplicationInstance struct {
	client *client.Client
}

// NewApplicationInstance creates a new ApplicationInstance.
func NewApplicationInstance(client *client.Client) *ApplicationInstance {
	return &ApplicationInstance{client: client}
}

func appPath(uuid string, rest ...string) string {
	p := "applications/" + url.PathEscape(uuid)
	for _, r := range rest {
		p += "/" + r
	}
	return p
}

// List retrieves all applications.
//
// GET /api/v1/applications
func (a *ApplicationInstance) List(ctx context.Context) (*[]Application, error) {
	res := &[]Application{}
	if err := a.client.Do(ctx, "GET", "applications", nil, nil, res); err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}
	return res, nil
}

// ListByTag retrieves the applications that have the given tag.
//
// GET /api/v1/applications?tag=<tag>
func (a *ApplicationInstance) ListByTag(ctx context.Context, tag string) (*[]Application, error) {
	res := &[]Application{}
	if err := a.client.Do(ctx, "GET", "applications", url.Values{"tag": {tag}}, nil, res); err != nil {
		return nil, fmt.Errorf("failed to list applications by tag %s: %w", tag, err)
	}
	return res, nil
}

// Get retrieves a specific application by UUID.
//
// GET /api/v1/applications/{uuid}
func (a *ApplicationInstance) Get(ctx context.Context, uuid string) (*Application, error) {
	if uuid == "" {
		return nil, errors.New("UUID is required")
	}

	res := &Application{}
	if err := a.client.Do(ctx, "GET", appPath(uuid), nil, nil, res); err != nil {
		return nil, fmt.Errorf("failed to get application %s: %w", uuid, err)
	}
	return res, nil
}

// DeleteApplicationOptions controls what Delete removes besides the application.
type DeleteApplicationOptions struct {
	DeleteConfigurations    *bool
	DeleteVolumes           *bool
	DockerCleanup           *bool
	DeleteConnectedNetworks *bool
	// DeleteBackups also deletes the volume backups and their files.
	DeleteBackups *bool
}

func (o *DeleteApplicationOptions) values() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	setBool(q, "delete_configurations", o.DeleteConfigurations)
	setBool(q, "delete_volumes", o.DeleteVolumes)
	setBool(q, "docker_cleanup", o.DockerCleanup)
	setBool(q, "delete_connected_networks", o.DeleteConnectedNetworks)
	setBool(q, "delete_backups", o.DeleteBackups)
	return q
}

func setBool(q url.Values, key string, v *bool) {
	if v != nil {
		q.Set(key, fmt.Sprintf("%t", *v))
	}
}

// Delete removes an application.
//
// DELETE /api/v1/applications/{uuid}
func (a *ApplicationInstance) Delete(ctx context.Context, uuid string, opts *DeleteApplicationOptions) error {
	if uuid == "" {
		return errors.New("UUID is required")
	}

	if err := a.client.Do(ctx, "DELETE", appPath(uuid), opts.values(), nil, nil); err != nil {
		return fmt.Errorf("failed to delete application %s: %w", uuid, err)
	}
	return nil
}

// StartOptions controls Start behavior.
type StartOptions struct {
	// Force rebuilds without cache.
	Force *bool
	// InstantDeploy skips the deployment queue.
	InstantDeploy *bool
}

// StartResponse is the response from starting (deploying) an application.
type StartResponse struct {
	Message        string `json:"message"`
	DeploymentUUID string `json:"deployment_uuid"`
}

// Start deploys an application.
//
// POST /api/v1/applications/{uuid}/start
func (a *ApplicationInstance) Start(ctx context.Context, uuid string, opts *StartOptions) (*StartResponse, error) {
	if uuid == "" {
		return nil, errors.New("UUID is required")
	}

	q := url.Values{}
	if opts != nil {
		setBool(q, "force", opts.Force)
		setBool(q, "instant_deploy", opts.InstantDeploy)
	}

	res := &StartResponse{}
	if err := a.client.Do(ctx, "POST", appPath(uuid, "start"), q, nil, res); err != nil {
		return nil, fmt.Errorf("failed to start application %s: %w", uuid, err)
	}
	return res, nil
}

// StopOptions controls Stop behavior.
type StopOptions struct {
	// DockerCleanup prunes networks, build cache and unused images after stopping. Defaults to true on the API.
	DockerCleanup *bool
}

// Stop stops an application.
//
// POST /api/v1/applications/{uuid}/stop
func (a *ApplicationInstance) Stop(ctx context.Context, uuid string, opts *StopOptions) error {
	if uuid == "" {
		return errors.New("UUID is required")
	}

	q := url.Values{}
	if opts != nil {
		setBool(q, "docker_cleanup", opts.DockerCleanup)
	}

	if err := a.client.Do(ctx, "POST", appPath(uuid, "stop"), q, nil, nil); err != nil {
		return fmt.Errorf("failed to stop application %s: %w", uuid, err)
	}
	return nil
}

// RestartResponse is the response from restarting an application.
type RestartResponse struct {
	Message        string `json:"message"`
	DeploymentUUID string `json:"deployment_uuid"`
}

// Restart restarts an application.
//
// POST /api/v1/applications/{uuid}/restart
func (a *ApplicationInstance) Restart(ctx context.Context, uuid string) (*RestartResponse, error) {
	if uuid == "" {
		return nil, errors.New("UUID is required")
	}

	res := &RestartResponse{}
	if err := a.client.Do(ctx, "POST", appPath(uuid, "restart"), nil, nil, res); err != nil {
		return nil, fmt.Errorf("failed to restart application %s: %w", uuid, err)
	}
	return res, nil
}

// Update updates an application. Only the non-nil fields of data are sent.
//
// When data has no field set the call is a no-op and no request is sent:
// Coolify rejects an empty JSON body with 400 "Empty JSON.".
//
// PATCH /api/v1/applications/{uuid}
func (a *ApplicationInstance) Update(ctx context.Context, uuid string, data *UpdateApplicationDTO) error {
	if uuid == "" {
		return errors.New("UUID is required")
	}

	empty, err := client.IsEmptyJSONObject(data)
	if err != nil {
		return fmt.Errorf("failed to encode update request: %w", err)
	}
	if empty {
		return nil
	}

	if err := a.client.Do(ctx, "PATCH", appPath(uuid), nil, data, nil); err != nil {
		return fmt.Errorf("failed to update application %s: %w", uuid, err)
	}
	return nil
}
