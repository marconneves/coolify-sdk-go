package coolify_sdk

import (
	"context"
	"errors"
	"testing"

	tu "github.com/marconneves/coolify-sdk-go/internal/testutil"
)

var bg = context.Background()

func newTestSdk(t *testing.T, e tu.Expect) (*Sdk, *int) {
	srv, hits := tu.Server(t, e)
	return Init(srv.URL, "token"), hits
}

func TestInitWiresEveryGroup(t *testing.T) {
	s := Init("http://x", "t")
	if s.Api == nil || s.Team == nil || s.Server == nil || s.PrivateKey == nil || s.Project == nil || s.Database == nil ||
		s.Application == nil || s.Service == nil || s.Deployment == nil || s.Destination == nil || s.Tag == nil ||
		s.S3Storage == nil || s.GitApp == nil || s.Notification == nil || s.Security == nil || s.CloudProvider == nil {
		t.Fatal("an API group is not initialized")
	}
}

func TestHealth(t *testing.T) {
	s, _ := newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/health", Response: "OK"})
	got, err := s.Health(bg)
	if err != nil || got != "OK" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	res, err := s.HeathCheck()
	if err != nil || *res != "success" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestDisableUsesPOST(t *testing.T) {
	s, _ := newTestSdk(t, tu.Expect{Method: "POST", Path: "/api/v1/disable", Response: `{"message":"API disabled."}`})
	res, err := s.Api.Disable()
	if err != nil || *res != "success" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestEnableRemoved(t *testing.T) {
	s, hits := newTestSdk(t, tu.Expect{})
	if _, err := s.Api.Enable(); !errors.Is(err, ErrEnableAPIRemoved) || *hits != 0 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestTeams(t *testing.T) {
	s, _ := newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/teams", Response: "[" + tu.SchemaSample(t, "Team") + "]"})
	if res, err := s.Team.List(); err != nil || len(*res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/teams/3", Response: tu.SchemaSample(t, "Team")})
	if res, err := s.Team.Get(3); err != nil || res.Name == "" {
		t.Fatalf("res=%v err=%v", res, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/teams/3/members", Response: "[" + tu.SchemaSample(t, "User") + "]"})
	if res, err := s.Team.Members(3); err != nil || len(*res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestProjects(t *testing.T) {
	s, _ := newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/projects", Response: "[" + tu.SchemaSample(t, "Project") + "]"})
	if res, err := s.Project.List(); err != nil || len(*res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/projects/p-1", Response: tu.SchemaSample(t, "Project")})
	if res, err := s.Project.Get("p-1"); err != nil || res.UUID == "" {
		t.Fatalf("res=%v err=%v", res, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "POST", Path: "/api/v1/projects", Status: 201, Body: `{"name":"p"}`, Response: `{"uuid":"p-new"}`})
	if uuid, err := s.Project.Create(&CreateProjectDTO{Name: tu.Ptr("p")}); err != nil || *uuid != "p-new" {
		t.Fatalf("uuid=%v err=%v", uuid, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "PATCH", Path: "/api/v1/projects/p-1", Status: 201, Body: `{"description":"d"}`, Response: `{"uuid":"p-1"}`})
	if err := s.Project.Update("p-1", &UpdateProjectDTO{Description: tu.Ptr("d")}); err != nil {
		t.Fatal(err)
	}
	s, hits := newTestSdk(t, tu.Expect{Method: "PATCH", Path: "/api/v1/projects/p-1"})
	if err := s.Project.Update("p-1", &UpdateProjectDTO{}); err != nil || *hits != 0 {
		t.Fatalf("empty update must be a no-op: err=%v hits=%d", err, *hits)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "DELETE", Path: "/api/v1/projects/p-1", Response: `{"message":"Project deleted."}`})
	if err := s.Project.Delete("p-1"); err != nil {
		t.Fatal(err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/projects/p-1/production", Response: tu.SchemaSample(t, "Environment")})
	if res, err := s.Project.Environment("p-1", "production"); err != nil || res.Name == "" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestPrivateKeys(t *testing.T) {
	s, _ := newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/security/keys", Response: "[" + tu.SchemaSample(t, "PrivateKey") + "]"})
	if res, err := s.PrivateKey.List(); err != nil || len(*res) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "GET", Path: "/api/v1/security/keys/k-1", Response: tu.SchemaSample(t, "PrivateKey")})
	if res, err := s.PrivateKey.Get("k-1"); err != nil || res.UUID == "" {
		t.Fatalf("res=%v err=%v", res, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "POST", Path: "/api/v1/security/keys", Status: 201, Body: `{"name":"k","private_key":"PEM"}`, Response: `{"uuid":"k-new"}`})
	if uuid, err := s.PrivateKey.Create(&CreatePrivateKeyDTO{Name: "k", PrivateKey: "PEM"}); err != nil || *uuid != "k-new" {
		t.Fatalf("uuid=%v err=%v", uuid, err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "PATCH", Path: "/api/v1/security/keys/k-1", Status: 201, Body: `{"name":"k2"}`, Response: `{"uuid":"k-1"}`})
	if err := s.PrivateKey.Update("k-1", &UpdatePrivateKeyDTO{Name: tu.Ptr("k2")}); err != nil {
		t.Fatal(err)
	}
	s, _ = newTestSdk(t, tu.Expect{Method: "DELETE", Path: "/api/v1/security/keys/k-1"})
	if err := s.PrivateKey.Delete("k-1"); err != nil {
		t.Fatal(err)
	}
}
