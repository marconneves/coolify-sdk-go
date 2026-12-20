package application

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/marconneves/coolify-sdk-go/client"
)

// StaticSiteArchiveUpload is returned once the last chunk of a static site
// archive is uploaded and validated.
type StaticSiteArchiveUpload struct {
	UploadID string `json:"upload_id"`
	// Size of the archive in bytes.
	Size int64 `json:"size"`
	// SHA is the site version: the first 40 hex characters of the SHA-256 of the archive.
	SHA string `json:"sha"`
}

// UploadStaticSiteArchive uploads one chunk of a .tar, .tar.gz or .tgz static
// site archive. Set chunk.Fields["application_uuid"] to upload a new version
// of an existing archive site. The result is nil until the last chunk.
// Then create the application with CreateStaticSiteArchive or deploy a new
// version with DeployStaticSiteArchive.
//
// Requires Coolify 4.8.0-rc.2 or later.
//
// POST /api/v1/applications/archive/uploads (multipart/form-data, operationId: upload-static-site-archive)
func (a *ApplicationInstance) UploadStaticSiteArchive(ctx context.Context, chunk *client.ImportUploadChunk) (*StaticSiteArchiveUpload, error) {
	raw, err := a.client.UploadImportChunk(ctx, "applications/archive/uploads", chunk)
	if err != nil {
		return nil, err
	}
	return decodeArchiveUpload(raw)
}

// UploadStaticSiteArchiveFile uploads a whole archive of size bytes in chunks
// (chunkSize <= 0 uses client.DefaultChunkSize). applicationUUID is optional.
//
// Requires Coolify 4.8.0-rc.2 or later.
func (a *ApplicationInstance) UploadStaticSiteArchiveFile(ctx context.Context, uploadID, fileName string, r io.Reader, size, chunkSize int64, applicationUUID string) (*StaticSiteArchiveUpload, error) {
	var fields map[string]string
	if applicationUUID != "" {
		fields = map[string]string{"application_uuid": applicationUUID}
	}
	raw, err := a.client.UploadInChunks(ctx, "applications/archive/uploads", uploadID, fileName, r, size, chunkSize, fields)
	if err != nil {
		return nil, err
	}
	return decodeArchiveUpload(raw)
}

func decodeArchiveUpload(raw json.RawMessage) (*StaticSiteArchiveUpload, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := &StaticSiteArchiveUpload{}
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, fmt.Errorf("coolify: failed to decode upload response: %w", err)
	}
	return out, nil
}
