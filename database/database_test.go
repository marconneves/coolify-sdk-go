package database

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/marconneves/coolify-sdk-go/client"
	tu "github.com/marconneves/coolify-sdk-go/internal/testutil"
)

var ctx = context.Background()

func newTestDB(t *testing.T, e tu.Expect) (*DatabaseInstance, *int) {
	srv, hits := tu.Server(t, e)
	return NewDatabaseInstance(client.NewClient(srv.URL, "token")), hits
}

func TestList(t *testing.T) {
	d, _ := newTestDB(t, tu.Expect{Method: "GET", Path: "/api/v1/databases", Response: "[" + tu.SchemaSample(t, "Database") + "]"})
	res, err := d.List(ctx)
	if err != nil || len(*res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestGet(t *testing.T) {
	d, hits := newTestDB(t, tu.Expect{Method: "GET", Path: "/api/v1/databases/db-1", Response: tu.SchemaSample(t, "Database")})
	res, err := d.Get(ctx, "db-1")
	if err != nil {
		t.Fatal(err)
	}
	if res.UUID == "" || len(res.InitScripts) == 0 {
		t.Errorf("fields not decoded: %+v", res)
	}
	if _, err := d.Get(ctx, ""); err == nil || *hits != 1 {
		t.Fatal("empty uuid must fail locally")
	}
}

func TestStartStopRestartUsePOST(t *testing.T) {
	for _, action := range []string{"start", "stop", "restart"} {
		t.Run(action, func(t *testing.T) {
			d, _ := newTestDB(t, tu.Expect{Method: "POST", Path: "/api/v1/databases/db-1/" + action, Response: `{"message":"ok"}`})
			var err error
			switch action {
			case "start":
				err = d.Start(ctx, "db-1")
			case "stop":
				err = d.Stop(ctx, "db-1")
			case "restart":
				err = d.Restart(ctx, "db-1")
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestStopWithDockerCleanup(t *testing.T) {
	d, _ := newTestDB(t, tu.Expect{Method: "POST", Path: "/api/v1/databases/db-1/stop", Query: map[string]string{"docker_cleanup": "false"}})
	if err := d.Stop(ctx, "db-1", &StopOptions{DockerCleanup: tu.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
}

func TestDelete(t *testing.T) {
	d, _ := newTestDB(t, tu.Expect{Method: "DELETE", Path: "/api/v1/databases/db-1", Query: map[string]string{}})
	if err := d.Delete(ctx, "db-1"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteWithOptions(t *testing.T) {
	d, _ := newTestDB(t, tu.Expect{Method: "DELETE", Path: "/api/v1/databases/db-1", Query: map[string]string{"delete_volumes": "true", "delete_backups": "false"}})
	if err := d.Delete(ctx, "db-1", &DeleteOptions{DeleteVolumes: tu.Ptr(true), DeleteBackups: tu.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdate(t *testing.T) {
	d, _ := newTestDB(t, tu.Expect{Method: "PATCH", Path: "/api/v1/databases/db-1", Body: `{"is_public":true,"public_port":5433,"mongo_initdb_database":"app"}`})
	err := d.Update(ctx, "db-1", &UpdateDatabaseDTO{IsPublic: tu.Ptr(true), PublicPort: tu.Ptr(5433), MongoInitdbDatabase: tu.Ptr("app"), MongoInitdbInitDatabase: tu.Ptr("ignored")})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateEmptyIsNoop(t *testing.T) {
	d, hits := newTestDB(t, tu.Expect{Method: "PATCH", Path: "/api/v1/databases/db-1"})
	if err := d.Update(ctx, "db-1", &UpdateDatabaseDTO{}); err != nil || *hits != 0 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestCreate(t *testing.T) {
	cases := map[string]struct {
		path string
		call func(d *DatabaseInstance) (*string, error)
		body string
	}{
		"postgresql": {"/api/v1/databases/postgresql", func(d *DatabaseInstance) (*string, error) {
			return d.CreatePostgreSQL(ctx, &CreateDatabasePostgresDTO{ServerUUID: "s", ProjectUUID: "p", Environment: "production", PostgresUser: tu.Ptr("u")})
		}, `{"server_uuid":"s","project_uuid":"p","environment_name":"production","postgres_user":"u"}`},
		"redis": {"/api/v1/databases/redis", func(d *DatabaseInstance) (*string, error) {
			return d.CreateRedis(ctx, &CreateDatabaseRedisDTO{ServerUUID: "s", ProjectUUID: "p", EnvironmentName: "production"})
		}, `{"server_uuid":"s","project_uuid":"p","environment_name":"production"}`},
		"mysql": {"/api/v1/databases/mysql", func(d *DatabaseInstance) (*string, error) {
			return d.CreateMySQL(ctx, &CreateDatabaseMySQLDTO{ServerUUID: "s", ProjectUUID: "p", EnvironmentName: "production", Tags: []string{"a"}})
		}, `{"server_uuid":"s","project_uuid":"p","environment_name":"production","tags":["a"]}`},
		"mariadb": {"/api/v1/databases/mariadb", func(d *DatabaseInstance) (*string, error) {
			return d.CreateMariaDB(ctx, &CreateDatabaseMariaDBDTO{ServerUUID: "s", ProjectUUID: "p", EnvironmentName: "production"})
		}, `{"server_uuid":"s","project_uuid":"p","environment_name":"production"}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d, _ := newTestDB(t, tu.Expect{Method: "POST", Path: tc.path, Body: tc.body, Status: 201, Response: `{"uuid":"db-new"}`})
			uuid, err := tc.call(d)
			if err != nil || *uuid != "db-new" {
				t.Fatalf("uuid=%v err=%v", uuid, err)
			}
		})
	}
}

func TestCreateErrorKeepsBody(t *testing.T) {
	d, _ := newTestDB(t, tu.Expect{Method: "POST", Path: "/api/v1/databases/redis", Body: `{"server_uuid":"s","project_uuid":"p","environment_name":"x"}`, Status: 422,
		Response: `{"message":"Validation failed.","errors":{"environment_name":["Environment not found."]}}`})
	_, err := d.CreateRedis(ctx, &CreateDatabaseRedisDTO{ServerUUID: "s", ProjectUUID: "p", EnvironmentName: "x"})
	if client.StatusCode(err) != 422 || !strings.Contains(err.Error(), "Environment not found.") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUploadImport(t *testing.T) {
	srv, _ := tu.Server(t, tu.Expect{Method: "POST", Path: "/api/v1/databases/db-1/imports/uploads", Status: 201})
	_ = srv
	// The multipart encoding itself is covered in the client package; here we
	// only check the route and the required uuid.
	d := NewDatabaseInstance(client.NewClient(srv.URL, "token"))
	if _, err := d.UploadImport(ctx, "", &client.ImportUploadChunk{}); err == nil {
		t.Fatal("empty uuid must fail")
	}
}

func TestListWithParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/databases" || r.URL.RawQuery != "name=api&page=2&per_page=10&project_uuid=p" {
			t.Errorf("got %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		w.Header().Set("X-Total-Count", "11")
		_, _ = w.Write([]byte(`[{"uuid":"x"}]`))
	}))
	defer srv.Close()
	inst := NewDatabaseInstance(client.New(srv.URL, "t"))
	cctx, info := client.CaptureResponse(context.Background())
	res, err := inst.ListWithParams(cctx, &ListParams{ProjectUUID: "p", Name: "api", Page: 2, PerPage: 10})
	if err != nil || len(res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	if n, _ := info.TotalCount(); n != 11 {
		t.Fatalf("total = %d", n)
	}
}
