package application

import (
	"context"
	"fmt"
)

// CreateDockerImageResponse is the response returned when creating a Docker image
// application.
type CreateDockerImageResponse struct {
	UUID string `json:"uuid"`
}

// CreateDockerImage creates a new application from a prebuilt Docker image.
//
// POST /api/v1/applications/dockerimage
func (a *ApplicationInstance) CreateDockerImage(ctx context.Context, data *CreateDockerImageDTO) (*string, error) {
	response := &CreateDockerImageResponse{}
	if err := a.client.Do(ctx, "POST", "applications/dockerimage", nil, data, response); err != nil {
		return nil, fmt.Errorf("failed to create docker image application: %w", err)
	}
	return &response.UUID, nil
}
