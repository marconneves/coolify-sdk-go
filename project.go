package coolify_sdk

import (
	"context"
	"errors"
	"net/url"
	"time"

	client "github.com/marconneves/coolify-sdk-go/client"
)

// ProjectInstance provides the Projects API.
type ProjectInstance struct {
	client *client.Client
}

func projectPath(uuid string, rest ...string) string {
	p := "projects/" + url.PathEscape(uuid)
	for _, r := range rest {
		p += "/" + url.PathEscape(r)
	}
	return p
}

// List lists all projects.
//
// GET /api/v1/projects
func (t *ProjectInstance) List() (*[]Project, error) {
	return t.ListWithContext(context.Background())
}

// ListWithContext lists all projects.
//
// GET /api/v1/projects
func (t *ProjectInstance) ListWithContext(ctx context.Context) (*[]Project, error) {
	res := &[]Project{}
	if err := t.client.Do(ctx, "GET", "projects", nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// Get gets a project by UUID.
//
// GET /api/v1/projects/{uuid}
func (t *ProjectInstance) Get(uuid string) (*Project, error) {
	return t.GetWithContext(context.Background(), uuid)
}

// GetWithContext gets a project by UUID.
//
// GET /api/v1/projects/{uuid}
func (t *ProjectInstance) GetWithContext(ctx context.Context, uuid string) (*Project, error) {
	if uuid == "" {
		return nil, errors.New("uuid is required")
	}
	res := &Project{}
	if err := t.client.Do(ctx, "GET", projectPath(uuid), nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// CreateProjectResponse is the response of Create.
type CreateProjectResponse struct {
	UUID string `json:"uuid"`
}

// Create creates a project and returns its UUID.
//
// POST /api/v1/projects
func (t *ProjectInstance) Create(project *CreateProjectDTO) (*string, error) {
	return t.CreateWithContext(context.Background(), project)
}

// CreateWithContext creates a project and returns its UUID.
//
// POST /api/v1/projects
func (t *ProjectInstance) CreateWithContext(ctx context.Context, project *CreateProjectDTO) (*string, error) {
	res := &CreateProjectResponse{}
	if err := t.client.Do(ctx, "POST", "projects", nil, project, res); err != nil {
		return nil, err
	}
	return &res.UUID, nil
}

// Delete deletes a project.
//
// DELETE /api/v1/projects/{uuid}
func (t *ProjectInstance) Delete(uuid string) error {
	return t.DeleteWithContext(context.Background(), uuid)
}

// DeleteWithContext deletes a project.
//
// DELETE /api/v1/projects/{uuid}
func (t *ProjectInstance) DeleteWithContext(ctx context.Context, uuid string) error {
	if uuid == "" {
		return errors.New("uuid is required")
	}
	return t.client.Do(ctx, "DELETE", projectPath(uuid), nil, nil, nil)
}

// Update updates a project. An update with no field set is a no-op.
//
// PATCH /api/v1/projects/{uuid}
func (t *ProjectInstance) Update(uuid string, project *UpdateProjectDTO) error {
	return t.UpdateWithContext(context.Background(), uuid, project)
}

// UpdateWithContext updates a project. An update with no field set is a no-op.
//
// PATCH /api/v1/projects/{uuid}
func (t *ProjectInstance) UpdateWithContext(ctx context.Context, uuid string, project *UpdateProjectDTO) error {
	if uuid == "" {
		return errors.New("uuid is required")
	}
	empty, err := client.IsEmptyJSONObject(project)
	if err != nil {
		return err
	}
	if empty {
		return nil
	}
	return t.client.Do(ctx, "PATCH", projectPath(uuid), nil, project, nil)
}

// EnvironmentData is an environment of a project.
type EnvironmentData struct {
	Id          int64     `json:"id"`
	UUID        string    `json:"uuid"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ProjectID   int64     `json:"project_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Environment gets an environment of a project by name or UUID.
//
// GET /api/v1/projects/{uuid}/{environment_name_or_uuid}
func (t *ProjectInstance) Environment(uuid string, environment string) (*EnvironmentData, error) {
	return t.EnvironmentWithContext(context.Background(), uuid, environment)
}

// EnvironmentWithContext gets an environment of a project by name or UUID.
//
// GET /api/v1/projects/{uuid}/{environment_name_or_uuid}
func (t *ProjectInstance) EnvironmentWithContext(ctx context.Context, uuid string, environment string) (*EnvironmentData, error) {
	if uuid == "" {
		return nil, errors.New("uuid is required")
	}
	if environment == "" {
		return nil, errors.New("environment is required")
	}
	res := &EnvironmentData{}
	if err := t.client.Do(ctx, "GET", projectPath(uuid, environment), nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}
