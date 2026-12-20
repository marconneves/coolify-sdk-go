package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
)

// ImportUploadChunk is one chunk of a backup file uploaded for a database
// import (multipart/form-data, schema DatabaseImportUpload). Send every chunk
// of a file with the same UploadID. The API answers 200 until the last chunk,
// then 201.
type ImportUploadChunk struct {
	// UploadID identifies the upload (a UUID chosen by the client). Required.
	UploadID string
	// FileName must have a supported backup extension (e.g. dump.sql.gz). Required.
	FileName string
	// File is the content of the chunk. Required.
	File io.Reader
	// ChunkIndex is the zero-based index of the chunk.
	ChunkIndex *int
	// TotalChunkCount is the number of chunks.
	TotalChunkCount *int
	// ChunkSize is the chunk size in bytes.
	ChunkSize *int64
	// ChunkByteOffset is the byte offset of the chunk in the file.
	ChunkByteOffset *int64
	// TotalFileSize is the total file size in bytes. Required when
	// TotalChunkCount is more than 1. Uploads above 10 GiB are refused.
	TotalFileSize *int64
}

// UploadImportChunk posts one ImportUploadChunk to path (relative to /api/v1/)
// and returns the raw JSON response, if any.
func (client *Client) UploadImportChunk(ctx context.Context, path string, chunk *ImportUploadChunk) (json.RawMessage, error) {
	if chunk == nil || chunk.File == nil {
		return nil, errors.New("coolify: chunk file is required")
	}
	if chunk.UploadID == "" {
		return nil, errors.New("coolify: upload_id is required")
	}
	if chunk.FileName == "" {
		return nil, errors.New("coolify: file name is required")
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fields := [][2]string{{"upload_id", chunk.UploadID}}
	if chunk.ChunkIndex != nil {
		fields = append(fields, [2]string{"dzchunkindex", strconv.Itoa(*chunk.ChunkIndex)})
	}
	if chunk.TotalChunkCount != nil {
		fields = append(fields, [2]string{"dztotalchunkcount", strconv.Itoa(*chunk.TotalChunkCount)})
	}
	for _, f := range []struct {
		key string
		v   *int64
	}{{"dzchunksize", chunk.ChunkSize}, {"dzchunkbyteoffset", chunk.ChunkByteOffset}, {"dztotalfilesize", chunk.TotalFileSize}} {
		if f.v != nil {
			fields = append(fields, [2]string{f.key, strconv.FormatInt(*f.v, 10)})
		}
	}
	for _, f := range fields {
		if err := w.WriteField(f[0], f[1]); err != nil {
			return nil, fmt.Errorf("coolify: failed to build multipart body: %w", err)
		}
	}
	part, err := w.CreateFormFile("file", chunk.FileName)
	if err != nil {
		return nil, fmt.Errorf("coolify: failed to build multipart body: %w", err)
	}
	if _, err := io.Copy(part, chunk.File); err != nil {
		return nil, fmt.Errorf("coolify: failed to read chunk: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("coolify: failed to build multipart body: %w", err)
	}

	var out json.RawMessage
	if err := client.DoRaw(ctx, "POST", path, &buf, w.FormDataContentType(), &out); err != nil {
		return nil, err
	}
	return out, nil
}
