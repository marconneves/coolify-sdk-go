package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUploadImportChunk(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/api/v1/databases/db/imports/uploads" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parse multipart: %v", err)
		}
		if got := r.FormValue("upload_id"); got != "u-1" {
			t.Errorf("upload_id = %q", got)
		}
		if got := r.FormValue("dzchunkindex"); got != "0" {
			t.Errorf("dzchunkindex = %q", got)
		}
		f, hdr, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("file: %v", err)
		}
		b, _ := io.ReadAll(f)
		if hdr.Filename != "dump.sql" || string(b) != "SELECT 1;" {
			t.Errorf("file = %s %q", hdr.Filename, b)
		}
		w.WriteHeader(201)
	}))
	defer srv.Close()

	idx := 0
	_, err := NewClient(srv.URL, "t").UploadImportChunk(context.Background(), "databases/db/imports/uploads", &ImportUploadChunk{
		UploadID: "u-1", FileName: "dump.sql", File: strings.NewReader("SELECT 1;"), ChunkIndex: &idx,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient(srv.URL, "t").UploadImportChunk(context.Background(), "x", &ImportUploadChunk{}); err == nil {
		t.Fatal("expected validation error")
	}
}
