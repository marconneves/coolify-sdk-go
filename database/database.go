package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/marconneves/coolify-sdk-go/client"
)

// DatabaseInstance provides methods to interact with database resources.
type DatabaseInstance struct {
	client *client.Client
}

// NewDatabaseInstance creates a new DatabaseInstance.
func NewDatabaseInstance(client *client.Client) *DatabaseInstance {
	return &DatabaseInstance{client: client}
}

func dbPath(uuid string, rest ...string) string {
	p := "databases/" + url.PathEscape(uuid)
	for _, r := range rest {
		p += "/" + r
	}
	return p
}

func setBool(q url.Values, key string, v *bool) {
	if v != nil {
		q.Set(key, fmt.Sprintf("%t", *v))
	}
}

// List retrieves all database instances.
//
// GET /api/v1/databases
func (d *DatabaseInstance) List(ctx context.Context) (*[]Database, error) {
	res := &[]Database{}
	if err := d.client.Do(ctx, "GET", "databases", nil, nil, res); err != nil {
		return nil, fmt.Errorf("failed to list databases: %w", err)
	}
	return res, nil
}

// Get retrieves a specific database instance by UUID.
//
// GET /api/v1/databases/{uuid}
func (d *DatabaseInstance) Get(ctx context.Context, uuid string) (*Database, error) {
	if uuid == "" {
		return nil, errors.New("UUID is required")
	}
	res := &Database{}
	if err := d.client.Do(ctx, "GET", dbPath(uuid), nil, nil, res); err != nil {
		return nil, fmt.Errorf("failed to get database %s: %w", uuid, err)
	}
	return res, nil
}

// Start starts a database instance.
//
// POST /api/v1/databases/{uuid}/start
func (d *DatabaseInstance) Start(ctx context.Context, uuid string) error {
	if uuid == "" {
		return errors.New("UUID is required")
	}
	if err := d.client.Do(ctx, "POST", dbPath(uuid, "start"), nil, nil, nil); err != nil {
		return fmt.Errorf("failed to start database %s: %w", uuid, err)
	}
	return nil
}

// StopOptions controls Stop.
type StopOptions struct {
	// DockerCleanup prunes networks, build cache and unused images after stopping. Defaults to true on the API.
	DockerCleanup *bool
}

// Stop stops a database instance. opts is optional.
//
// POST /api/v1/databases/{uuid}/stop
func (d *DatabaseInstance) Stop(ctx context.Context, uuid string, opts ...*StopOptions) error {
	if uuid == "" {
		return errors.New("UUID is required")
	}
	q := url.Values{}
	if len(opts) > 0 && opts[0] != nil {
		setBool(q, "docker_cleanup", opts[0].DockerCleanup)
	}
	if err := d.client.Do(ctx, "POST", dbPath(uuid, "stop"), q, nil, nil); err != nil {
		return fmt.Errorf("failed to stop database %s: %w", uuid, err)
	}
	return nil
}

// Restart restarts a database instance.
//
// POST /api/v1/databases/{uuid}/restart
func (d *DatabaseInstance) Restart(ctx context.Context, uuid string) error {
	if uuid == "" {
		return errors.New("UUID is required")
	}
	if err := d.client.Do(ctx, "POST", dbPath(uuid, "restart"), nil, nil, nil); err != nil {
		return fmt.Errorf("failed to restart database %s: %w", uuid, err)
	}
	return nil
}

// DeleteOptions controls what Delete removes besides the database.
type DeleteOptions struct {
	DeleteConfigurations    *bool
	DeleteVolumes           *bool
	DockerCleanup           *bool
	DeleteConnectedNetworks *bool
	// DeleteBackups also deletes the backups and their files.
	DeleteBackups *bool
}

// Delete removes a database instance. opts is optional.
//
// DELETE /api/v1/databases/{uuid}
func (d *DatabaseInstance) Delete(ctx context.Context, uuid string, opts ...*DeleteOptions) error {
	if uuid == "" {
		return errors.New("UUID is required")
	}
	q := url.Values{}
	if len(opts) > 0 && opts[0] != nil {
		o := opts[0]
		setBool(q, "delete_configurations", o.DeleteConfigurations)
		setBool(q, "delete_volumes", o.DeleteVolumes)
		setBool(q, "docker_cleanup", o.DockerCleanup)
		setBool(q, "delete_connected_networks", o.DeleteConnectedNetworks)
		setBool(q, "delete_backups", o.DeleteBackups)
	}
	if err := d.client.Do(ctx, "DELETE", dbPath(uuid), q, nil, nil); err != nil {
		return fmt.Errorf("failed to delete database %s: %w", uuid, err)
	}
	return nil
}

// Update updates a database instance. Only the non-nil fields of data are
// sent; an update with no field set is a no-op (Coolify rejects an empty
// JSON body with 400).
//
// PATCH /api/v1/databases/{uuid}
func (d *DatabaseInstance) Update(ctx context.Context, uuid string, data *UpdateDatabaseDTO) error {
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
	if err := d.client.Do(ctx, "PATCH", dbPath(uuid), nil, data, nil); err != nil {
		return fmt.Errorf("failed to update database %s: %w", uuid, err)
	}
	return nil
}

type createResponse struct {
	UUID string `json:"uuid"`
}

func (d *DatabaseInstance) create(ctx context.Context, kind string, data any) (*string, error) {
	res := &createResponse{}
	if err := d.client.Do(ctx, "POST", "databases/"+kind, nil, data, res); err != nil {
		return nil, fmt.Errorf("failed to create %s database: %w", kind, err)
	}
	return &res.UUID, nil
}

// CreateDatabasePostgresResponse represents the response when creating a PostgreSQL database.
type CreateDatabasePostgresResponse = createResponse

// CreateDatabaseRedisResponse represents the response when creating a Redis database.
type CreateDatabaseRedisResponse = createResponse

// CreateDatabaseMySQLResponse represents the response when creating a MySQL database.
type CreateDatabaseMySQLResponse = createResponse

// CreateDatabaseMariaDBResponse represents the response when creating a MariaDB database.
type CreateDatabaseMariaDBResponse = createResponse

// CreatePostgreSQL creates a PostgreSQL database and returns its UUID.
//
// POST /api/v1/databases/postgresql
func (d *DatabaseInstance) CreatePostgreSQL(ctx context.Context, data *CreateDatabasePostgresDTO) (*string, error) {
	return d.create(ctx, "postgresql", data)
}

// CreateRedis creates a Redis database and returns its UUID.
//
// POST /api/v1/databases/redis
func (d *DatabaseInstance) CreateRedis(ctx context.Context, data *CreateDatabaseRedisDTO) (*string, error) {
	return d.create(ctx, "redis", data)
}

// CreateMySQL creates a MySQL database and returns its UUID.
//
// POST /api/v1/databases/mysql
func (d *DatabaseInstance) CreateMySQL(ctx context.Context, data *CreateDatabaseMySQLDTO) (*string, error) {
	return d.create(ctx, "mysql", data)
}

// CreateMariaDB creates a MariaDB database and returns its UUID.
//
// POST /api/v1/databases/mariadb
func (d *DatabaseInstance) CreateMariaDB(ctx context.Context, data *CreateDatabaseMariaDBDTO) (*string, error) {
	return d.create(ctx, "mariadb", data)
}

// UploadImport uploads one chunk of a backup file to import into the
// database. Then call CreateImport with the same upload_id.
//
// POST /api/v1/databases/{uuid}/imports/uploads (multipart/form-data)
func (d *DatabaseInstance) UploadImport(ctx context.Context, uuid string, chunk *client.ImportUploadChunk) (json.RawMessage, error) {
	if uuid == "" {
		return nil, errors.New("UUID is required")
	}
	return d.client.UploadImportChunk(ctx, dbPath(uuid, "imports", "uploads"), chunk)
}

// InitScript is a PostgreSQL init script of a database.
type InitScript struct {
	Index    int    `json:"index"`
	Filename string `json:"filename"`
	Content  string `json:"content"`
}
