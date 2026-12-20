package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"

	"github.com/marconneves/coolify-sdk-go/client"
)

// UploadDatabaseImport uploads one chunk of a backup file to import into a
// database of a service. Then call CreateDatabaseImport with the same upload_id.
//
// POST /api/v1/services/{uuid}/databases/{database_uuid}/imports/uploads (multipart/form-data)
func (x *ServiceInstance) UploadDatabaseImport(ctx context.Context, uuid, databaseUUID string, chunk *client.ImportUploadChunk) (json.RawMessage, error) {
	if uuid == "" || databaseUUID == "" {
		return nil, errors.New("coolify: uuid and database_uuid are required")
	}
	path := "services/" + url.PathEscape(uuid) + "/databases/" + url.PathEscape(databaseUUID) + "/imports/uploads"
	return x.client.UploadImportChunk(ctx, path, chunk)
}
