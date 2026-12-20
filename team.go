package coolify_sdk

import (
	"context"
	"strconv"

	client "github.com/marconneves/coolify-sdk-go/client"
)

// TeamInstance provides the Teams API.
type TeamInstance struct {
	client *client.Client
}

// List lists the teams of the token's user.
//
// GET /api/v1/teams
func (t *TeamInstance) List() (*[]Team, error) {
	return t.ListWithContext(context.Background())
}

// ListWithContext lists the teams of the token's user.
//
// GET /api/v1/teams
func (t *TeamInstance) ListWithContext(ctx context.Context) (*[]Team, error) {
	res := &[]Team{}
	if err := t.client.Do(ctx, "GET", "teams", nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// Get gets a team by id.
//
// GET /api/v1/teams/{id}
func (t *TeamInstance) Get(id int) (*Team, error) {
	return t.GetWithContext(context.Background(), id)
}

// GetWithContext gets a team by id.
//
// GET /api/v1/teams/{id}
func (t *TeamInstance) GetWithContext(ctx context.Context, id int) (*Team, error) {
	res := &Team{}
	if err := t.client.Do(ctx, "GET", "teams/"+strconv.Itoa(id), nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// Members lists the members of a team.
//
// GET /api/v1/teams/{id}/members
func (t *TeamInstance) Members(id int) (*[]Member, error) {
	return t.MembersWithContext(context.Background(), id)
}

// MembersWithContext lists the members of a team.
//
// GET /api/v1/teams/{id}/members
func (t *TeamInstance) MembersWithContext(ctx context.Context, id int) (*[]Member, error) {
	res := &[]Member{}
	if err := t.client.Do(ctx, "GET", "teams/"+strconv.Itoa(id)+"/members", nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}
