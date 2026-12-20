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

func TestUploadInChunks(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		f, _, _ := r.FormFile("file")
		b, _ := io.ReadAll(f)
		got = append(got, r.FormValue("dzchunkindex")+":"+string(b)+":"+r.FormValue("application_uuid")+":"+r.FormValue("dztotalchunkcount"))
		if r.FormValue("dzchunkindex") == "2" {
			w.WriteHeader(201)
			_, _ = io.WriteString(w, `{"upload_id":"u","size":10}`)
		}
	}))
	defer srv.Close()

	out, err := NewClient(srv.URL, "t").UploadInChunks(context.Background(), "applications/archive/uploads", "u", "site.tgz",
		strings.NewReader("0123456789"), 10, 4, map[string]string{"application_uuid": "app"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"0:0123:app:3", "1:4567:app:3", "2:89:app:3"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("chunks = %v", got)
	}
	if string(out) != `{"upload_id":"u","size":10}` {
		t.Fatalf("out = %s", out)
	}
}
