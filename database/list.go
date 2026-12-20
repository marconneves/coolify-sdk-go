package database

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ListParams filters and paginates ListDatabasesWithParams (Coolify 4.8+; older
// versions ignore the filters and return everything). With Page or PerPage
// the list is paginated; read the total with client.CaptureResponse.
type ListParams struct {
	ProjectUUID     string
	EnvironmentUUID string
	ServerUUID      string
	// Status is a case-insensitive substring, e.g. "running" or "exited".
	Status string
	// Name is a case-insensitive substring.
	Name string
	// Tag filters by tag name.
	Tag     string
	Page    int
	PerPage int
}

func (p *ListParams) values() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	for k, v := range map[string]string{"project_uuid": p.ProjectUUID, "environment_uuid": p.EnvironmentUUID,
		"server_uuid": p.ServerUUID, "status": p.Status, "name": p.Name, "tag": p.Tag} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.PerPage > 0 {
		q.Set("per_page", strconv.Itoa(p.PerPage))
	}
	return q
}

// ListWithParams lists with filters and pagination.
//
// GET /api/v1/databases?project_uuid=&environment_uuid=&server_uuid=&status=&name=&tag=&page=&per_page=
func (d *DatabaseInstance) ListWithParams(ctx context.Context, params *ListParams) ([]Database, error) {
	var res []Database
	if err := d.client.Do(ctx, "GET", "databases", params.values(), nil, &res); err != nil {
		return nil, fmt.Errorf("failed to list databases: %w", err)
	}
	return res, nil
}
