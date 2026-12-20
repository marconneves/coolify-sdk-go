package application

import (
	"context"
	"errors"
	"fmt"
	"net/url"
)

type bulkEnvsRequest struct {
	Data []EnvDTO `json:"data"`
}

type createEnvResponse struct {
	UUID string `json:"uuid"`
}

// ListEnvs lists all environment variables for an application.
//
// GET /api/v1/applications/{uuid}/envs
func (a *ApplicationInstance) ListEnvs(ctx context.Context, applicationUUID string) (*[]EnvironmentVariable, error) {
	if applicationUUID == "" {
		return nil, errors.New("application UUID is required")
	}

	res := &[]EnvironmentVariable{}
	if err := a.client.Do(ctx, "GET", appPath(applicationUUID, "envs"), nil, nil, res); err != nil {
		return nil, fmt.Errorf("failed to list envs for application %s: %w", applicationUUID, err)
	}
	return res, nil
}

// CreateEnv creates a new environment variable for an application.
//
// POST /api/v1/applications/{uuid}/envs
func (a *ApplicationInstance) CreateEnv(ctx context.Context, applicationUUID string, env *EnvDTO) (*string, error) {
	if applicationUUID == "" {
		return nil, errors.New("application UUID is required")
	}

	response := &createEnvResponse{}
	if err := a.client.Do(ctx, "POST", appPath(applicationUUID, "envs"), nil, env, response); err != nil {
		return nil, fmt.Errorf("failed to create env for application %s: %w", applicationUUID, err)
	}
	return &response.UUID, nil
}

// UpdateEnv updates an existing environment variable for an application,
// identified by its key.
//
// PATCH /api/v1/applications/{uuid}/envs
func (a *ApplicationInstance) UpdateEnv(ctx context.Context, applicationUUID string, env *EnvDTO) (*EnvironmentVariable, error) {
	if applicationUUID == "" {
		return nil, errors.New("application UUID is required")
	}

	res := &EnvironmentVariable{}
	if err := a.client.Do(ctx, "PATCH", appPath(applicationUUID, "envs"), nil, env, res); err != nil {
		return nil, fmt.Errorf("failed to update env for application %s: %w", applicationUUID, err)
	}
	return res, nil
}

// UpdateEnvsBulk performs a bulk upsert of environment variables for an
// application. The API creates/updates entries by matching on the `key`
// field. An empty list is a no-op (the API rejects it with 400).
//
// PATCH /api/v1/applications/{uuid}/envs/bulk
func (a *ApplicationInstance) UpdateEnvsBulk(ctx context.Context, applicationUUID string, envs []EnvDTO) (*[]EnvironmentVariable, error) {
	if applicationUUID == "" {
		return nil, errors.New("application UUID is required")
	}
	if len(envs) == 0 {
		return &[]EnvironmentVariable{}, nil
	}

	res := &[]EnvironmentVariable{}
	if err := a.client.Do(ctx, "PATCH", appPath(applicationUUID, "envs", "bulk"), nil, &bulkEnvsRequest{Data: envs}, res); err != nil {
		return nil, fmt.Errorf("failed to bulk update envs for application %s: %w", applicationUUID, err)
	}
	return res, nil
}

// DeleteEnv deletes an environment variable from an application by its UUID.
//
// DELETE /api/v1/applications/{uuid}/envs/{env_uuid}
func (a *ApplicationInstance) DeleteEnv(ctx context.Context, applicationUUID, envUUID string) error {
	if applicationUUID == "" {
		return errors.New("application UUID is required")
	}
	if envUUID == "" {
		return errors.New("env UUID is required")
	}

	if err := a.client.Do(ctx, "DELETE", appPath(applicationUUID, "envs", url.PathEscape(envUUID)), nil, nil, nil); err != nil {
		return fmt.Errorf("failed to delete env %s for application %s: %w", envUUID, applicationUUID, err)
	}
	return nil
}
