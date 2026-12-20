package application

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/marconneves/coolify-sdk-go/client"
	tu "github.com/marconneves/coolify-sdk-go/internal/testutil"
)

func newTestApp(t *testing.T, e tu.Expect) (*ApplicationInstance, *int) {
	srv, hits := tu.Server(t, e)
	return NewApplicationInstance(client.NewClient(srv.URL, "token")), hits
}

var ctx = context.Background()

func TestList(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "GET", Path: "/api/v1/applications", Response: "[" + tu.SchemaSample(t, "Application") + "]"})
	res, err := a.List(ctx)
	if err != nil || len(*res) != 1 || (*res)[0].UUID == "" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestListByTag(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "GET", Path: "/api/v1/applications", Query: map[string]string{"tag": "prod"}, Response: "[]"})
	if _, err := a.ListByTag(ctx, "prod"); err != nil {
		t.Fatal(err)
	}
}

func TestGet(t *testing.T) {
	a, hits := newTestApp(t, tu.Expect{Method: "GET", Path: "/api/v1/applications/app-1", Response: tu.SchemaSample(t, "Application")})
	res, err := a.Get(ctx, "app-1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Name == "" || res.Settings == nil {
		t.Errorf("fields not decoded: %+v", res)
	}
	if _, err := a.Get(ctx, ""); err == nil || *hits != 1 {
		t.Fatal("empty uuid must fail locally")
	}
}

func TestGetNotFound(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "GET", Path: "/api/v1/applications/nope", Status: 404, Response: `{"message":"Application not found."}`})
	_, err := a.Get(ctx, "nope")
	if !client.IsNotFound(err) {
		t.Fatalf("want 404 APIError, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "DELETE", Path: "/api/v1/applications/app-1",
		Query:    map[string]string{"delete_volumes": "false", "delete_backups": "true"},
		Response: `{"message":"Application deleted."}`})
	err := a.Delete(ctx, "app-1", &DeleteApplicationOptions{DeleteVolumes: tu.Ptr(false), DeleteBackups: tu.Ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeleteWithoutOptions(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "DELETE", Path: "/api/v1/applications/app-1", Query: map[string]string{}})
	if err := a.Delete(ctx, "app-1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestStartUsesPOST(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "POST", Path: "/api/v1/applications/app-1/start",
		Query:    map[string]string{"force": "true", "instant_deploy": "true"},
		Response: `{"message":"Deployment request queued.","deployment_uuid":"dep-1"}`})
	res, err := a.Start(ctx, "app-1", &StartOptions{Force: tu.Ptr(true), InstantDeploy: tu.Ptr(true)})
	if err != nil || res.DeploymentUUID != "dep-1" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestStopUsesPOST(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "POST", Path: "/api/v1/applications/app-1/stop",
		Query: map[string]string{"docker_cleanup": "false"}, Response: `{"message":"Application stopping request queued."}`})
	if err := a.Stop(ctx, "app-1", &StopOptions{DockerCleanup: tu.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
}

func TestRestartUsesPOST(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "POST", Path: "/api/v1/applications/app-1/restart",
		Response: `{"message":"Restart request queued.","deployment_uuid":"dep-2"}`})
	res, err := a.Restart(ctx, "app-1")
	if err != nil || res.DeploymentUUID != "dep-2" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestUpdate(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "PATCH", Path: "/api/v1/applications/app-1",
		Body: `{"docker_registry_image_tag":"v2","is_auto_deploy_enabled":false}`, Response: `{"uuid":"app-1"}`})
	err := a.Update(ctx, "app-1", &UpdateApplicationDTO{DockerRegistryImageTag: tu.Ptr("v2"), IsAutoDeployEnabled: tu.Ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
}

// An update with nothing to change used to send "{}", which Coolify rejects
// with 400 "Empty JSON." (reported as "invalid token" by the old client).
func TestUpdateEmptyIsNoop(t *testing.T) {
	a, hits := newTestApp(t, tu.Expect{Method: "PATCH", Path: "/api/v1/applications/app-1"})
	if err := a.Update(ctx, "app-1", &UpdateApplicationDTO{}); err != nil {
		t.Fatal(err)
	}
	if err := a.Update(ctx, "app-1", nil); err != nil {
		t.Fatal(err)
	}
	if *hits != 0 {
		t.Fatalf("empty update reached the API %d times", *hits)
	}
}

// Fields the endpoint does not accept (they made Coolify answer 422) are not sent.
func TestUpdateDropsDeprecatedFields(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "PATCH", Path: "/api/v1/applications/app-1", Body: `{"name":"n"}`})
	err := a.Update(ctx, "app-1", &UpdateApplicationDTO{Name: tu.Ptr("n"), ProjectUUID: tu.Ptr("p"), ServerUUID: tu.Ptr("s"), EnvironmentName: tu.Ptr("e"), DestinationUUID: tu.Ptr("d")})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateErrorCarriesStatusAndBody(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "PATCH", Path: "/api/v1/applications/app-1", Body: `{"name":"n"}`, Status: 422,
		Response: `{"message":"Validation failed.","errors":{"name":["bad"]}}`})
	err := a.Update(ctx, "app-1", &UpdateApplicationDTO{Name: tu.Ptr("n")})
	if client.StatusCode(err) != 422 {
		t.Fatalf("want 422, got %v", err)
	}
}

func TestCreateDockerImage(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "POST", Path: "/api/v1/applications/dockerimage", Status: 201,
		Body:     `{"project_uuid":"p","server_uuid":"s","environment_name":"production","docker_registry_image_name":"nginx","ports_exposes":"80","docker_registry_image_tag":"1.27"}`,
		Response: `{"uuid":"new-app"}`})
	uuid, err := a.CreateDockerImage(ctx, &CreateDockerImageDTO{ProjectUUID: "p", ServerUUID: "s", EnvironmentName: "production",
		DockerRegistryImageName: "nginx", PortsExposes: "80", DockerRegistryImageTag: tu.Ptr("1.27")})
	if err != nil || *uuid != "new-app" {
		t.Fatalf("uuid=%v err=%v", uuid, err)
	}
}

func TestListEnvs(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "GET", Path: "/api/v1/applications/app-1/envs", Response: "[" + tu.SchemaSample(t, "EnvironmentVariable") + "]"})
	res, err := a.ListEnvs(ctx, "app-1")
	if err != nil || len(*res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestCreateEnv(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "POST", Path: "/api/v1/applications/app-1/envs", Status: 201,
		Body: `{"key":"K","value":"V","is_runtime":true}`, Response: `{"uuid":"env-1"}`})
	uuid, err := a.CreateEnv(ctx, "app-1", &EnvDTO{Key: "K", Value: "V", IsRuntime: tu.Ptr(true)})
	if err != nil || *uuid != "env-1" {
		t.Fatalf("uuid=%v err=%v", uuid, err)
	}
}

func TestUpdateEnv(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "PATCH", Path: "/api/v1/applications/app-1/envs", Status: 201,
		Body: `{"key":"K","value":"V2"}`, Response: tu.SchemaSample(t, "EnvironmentVariable")})
	if _, err := a.UpdateEnv(ctx, "app-1", &EnvDTO{Key: "K", Value: "V2"}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateEnvsBulk(t *testing.T) {
	a, hits := newTestApp(t, tu.Expect{Method: "PATCH", Path: "/api/v1/applications/app-1/envs/bulk", Status: 201,
		Body: `{"data":[{"key":"A","value":"1"},{"key":"B","value":"2","is_literal":true}]}`, Response: "[]"})
	if _, err := a.UpdateEnvsBulk(ctx, "app-1", []EnvDTO{{Key: "A", Value: "1"}, {Key: "B", Value: "2", IsLiteral: tu.Ptr(true)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.UpdateEnvsBulk(ctx, "app-1", nil); err != nil || *hits != 1 {
		t.Fatalf("empty bulk must be a no-op (hits=%d, err=%v)", *hits, err)
	}
}

func TestDeleteEnv(t *testing.T) {
	a, _ := newTestApp(t, tu.Expect{Method: "DELETE", Path: "/api/v1/applications/app-1/envs/env-1", Response: `{"message":"Environment variable deleted."}`})
	if err := a.DeleteEnv(ctx, "app-1", "env-1"); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteEnv(ctx, "app-1", ""); err == nil {
		t.Fatal("empty env uuid must fail")
	}
}

func TestUploadStaticSiteArchiveFile(t *testing.T) {
	a, hits := newTestApp(t, tu.Expect{Method: "POST", Path: "/api/v1/applications/archive/uploads", Status: 201, AnyBody: true,
		Response: `{"upload_id":"u","size":3,"sha":"abc"}`})
	res, err := a.UploadStaticSiteArchiveFile(ctx, "u", "site.tgz", strings.NewReader("abc"), 3, 0, "app-1")
	if err != nil || res.SHA != "abc" || *hits != 1 {
		t.Fatalf("res=%v err=%v hits=%d", res, err, *hits)
	}
}

func TestListWithParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/applications" || r.URL.RawQuery != "name=api&page=2&per_page=10&project_uuid=p" {
			t.Errorf("got %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		w.Header().Set("X-Total-Count", "11")
		_, _ = w.Write([]byte(`[{"uuid":"x"}]`))
	}))
	defer srv.Close()
	inst := NewApplicationInstance(client.New(srv.URL, "t"))
	cctx, info := client.CaptureResponse(context.Background())
	res, err := inst.ListWithParams(cctx, &ListParams{ProjectUUID: "p", Name: "api", Page: 2, PerPage: 10})
	if err != nil || len(res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	if n, _ := info.TotalCount(); n != 11 {
		t.Fatalf("total = %d", n)
	}
}
