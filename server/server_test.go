package server

import (
	"context"
	"strings"
	"testing"

	"github.com/marconneves/coolify-sdk-go/client"
	tu "github.com/marconneves/coolify-sdk-go/internal/testutil"
)

var ctx = context.Background()

func newTestServer(t *testing.T, e tu.Expect) (*ServerInstance, *int) {
	srv, hits := tu.Server(t, e)
	return NewServer(client.NewClient(srv.URL, "token")), hits
}

func TestList(t *testing.T) {
	// proxy as an empty PHP array must be tolerated.
	withEmptyProxy := strings.Replace(tu.SchemaSample(t, "Server"), `"proxy": {}`, `"proxy": []`, 1)
	s, _ := newTestServer(t, tu.Expect{Method: "GET", Path: "/api/v1/servers", Response: "[" + tu.SchemaSample(t, "Server") + "," + withEmptyProxy + "]"})
	res, err := s.List()
	if err != nil || len(*res) != 2 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	if (*res)[0].Settings == nil {
		t.Error("settings not decoded")
	}
}

func TestGet(t *testing.T) {
	s, hits := newTestServer(t, tu.Expect{Method: "GET", Path: "/api/v1/servers/srv-1", Response: tu.SchemaSample(t, "Server")})
	res, err := s.Get("srv-1")
	if err != nil || res.UUID == "" {
		t.Fatalf("res=%v err=%v", res, err)
	}
	if _, err := s.Get(""); err == nil || *hits != 1 {
		t.Fatal("empty uuid must fail locally")
	}
}

func TestCreate(t *testing.T) {
	s, _ := newTestServer(t, tu.Expect{Method: "POST", Path: "/api/v1/servers", Status: 201,
		Body:     `{"name":"n","description":"","ip":"10.0.0.1","port":22,"user":"root","private_key_uuid":"k","is_build_server":false,"instant_validate":true,"proxy_type":"traefik"}`,
		Response: `{"uuid":"srv-new"}`})
	uuid, err := s.Create(&CreateServerDTO{Name: "n", IP: "10.0.0.1", Port: 22, User: "root", PrivateKeyUUID: "k", InstantValidate: true, ProxyType: tu.Ptr("traefik")})
	if err != nil || *uuid != "srv-new" {
		t.Fatalf("uuid=%v err=%v", uuid, err)
	}
}

func TestDelete(t *testing.T) {
	s, _ := newTestServer(t, tu.Expect{Method: "DELETE", Path: "/api/v1/servers/srv-1", Query: map[string]string{}})
	if err := s.Delete("srv-1"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteWithOptions(t *testing.T) {
	s, _ := newTestServer(t, tu.Expect{Method: "DELETE", Path: "/api/v1/servers/srv-1", Query: map[string]string{"force": "true", "remove_ssh_key": "false"}})
	if err := s.DeleteWithContext(ctx, "srv-1", &DeleteServerOptions{Force: tu.Ptr(true), RemoveSSHKey: tu.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdate(t *testing.T) {
	s, _ := newTestServer(t, tu.Expect{Method: "PATCH", Path: "/api/v1/servers/srv-1", Status: 201, Body: `{"name":"n2","concurrent_builds":4}`, Response: tu.SchemaSample(t, "Server")})
	if err := s.Update("srv-1", &UpdateServerDTO{Name: "n2", ConcurrentBuilds: tu.Ptr(4)}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateEmptyIsNoop(t *testing.T) {
	s, hits := newTestServer(t, tu.Expect{Method: "PATCH", Path: "/api/v1/servers/srv-1"})
	if err := s.Update("srv-1", &UpdateServerDTO{}); err != nil || *hits != 0 {
		t.Fatalf("err=%v hits=%d", err, *hits)
	}
}

func TestResources(t *testing.T) {
	s, _ := newTestServer(t, tu.Expect{Method: "GET", Path: "/api/v1/servers/srv-1/resources",
		Response: `[{"id":1,"uuid":"u","name":"n","type":"application","created_at":"2026-01-02T03:04:05.000000Z","updated_at":"2026-01-02T03:04:05.000000Z","status":"running"}]`})
	res, err := s.Resources("srv-1")
	if err != nil || (*res)[0].Status != "running" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestDomains(t *testing.T) {
	s, _ := newTestServer(t, tu.Expect{Method: "GET", Path: "/api/v1/servers/srv-1/domains", Response: `[{"ip":"1.2.3.4","domains":["a.com"]}]`})
	res, err := s.Domains("srv-1")
	if err != nil || (*res)[0].IP != "1.2.3.4" || (*res)[0].Domains[0] != "a.com" {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestValidateUsesPOST(t *testing.T) {
	s, _ := newTestServer(t, tu.Expect{Method: "POST", Path: "/api/v1/servers/srv-1/validate", Status: 201, Response: `{"message":"Validation started."}`})
	if err := s.Validate("srv-1"); err != nil {
		t.Fatal(err)
	}
}
