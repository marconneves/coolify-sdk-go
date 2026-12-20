package service

import (
	"context"
	"strings"
	"testing"

	"github.com/marconneves/coolify-sdk-go/client"
	tu "github.com/marconneves/coolify-sdk-go/internal/testutil"
)

func TestUploadDatabaseImport(t *testing.T) {
	srv, hits := tu.Server(t, tu.Expect{Method: "POST", Path: "/api/v1/services/svc-1/databases/db-1/imports/uploads", Status: 201, AnyBody: true})
	x := NewService(client.NewClient(srv.URL, "token"))
	_, err := x.UploadDatabaseImport(context.Background(), "svc-1", "db-1", &client.ImportUploadChunk{UploadID: "u", FileName: "d.sql", File: strings.NewReader("x")})
	if err != nil || *hits != 1 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestUploadDatabaseImportRequiresIDs(t *testing.T) {
	x := NewService(client.NewClient("http://127.0.0.1:0", "token"))
	if _, err := x.UploadDatabaseImport(context.Background(), "svc-1", "", &client.ImportUploadChunk{}); err == nil {
		t.Fatal("expected error")
	}
}
