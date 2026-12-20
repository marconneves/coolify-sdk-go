//go:build integration

package coolify_sdk_test

// Read-only smoke tests against a real Coolify instance:
//
//	COOLIFY_HOST=https://coolify.example.com COOLIFY_TOKEN=... go test -tags integration ./tests/
//
// Nothing is created, changed or deleted.

import (
	"context"
	"os"
	"testing"

	sdk "github.com/marconneves/coolify-sdk-go"
)

func liveSdk(t *testing.T) *sdk.Sdk {
	host, token := os.Getenv("COOLIFY_HOST"), os.Getenv("COOLIFY_TOKEN")
	if host == "" || token == "" {
		t.Skip("COOLIFY_HOST and COOLIFY_TOKEN are not set")
	}
	return sdk.Init(host, token)
}

func TestLiveReadOnly(t *testing.T) {
	s := liveSdk(t)
	ctx := context.Background()

	checks := map[string]func() error{
		"health":       func() error { _, err := s.Health(ctx); return err },
		"version":      func() error { _, err := s.Api.Version(ctx); return err },
		"teams":        func() error { _, err := s.Team.List(); return err },
		"current team": func() error { _, err := s.Team.Current(ctx); return err },
		"projects":     func() error { _, err := s.Project.List(); return err },
		"servers":      func() error { _, err := s.Server.List(); return err },
		"keys":         func() error { _, err := s.PrivateKey.List(); return err },
		"applications": func() error { _, err := s.Application.List(ctx); return err },
		"databases":    func() error { _, err := s.Database.List(ctx); return err },
		"services":     func() error { _, err := s.Service.List(ctx, nil); return err },
		"deployments":  func() error { _, err := s.Deployment.List(ctx); return err },
		"resources":    func() error { _, err := s.Api.ListResources(ctx); return err },
		"tags":         func() error { _, err := s.Tag.List(ctx); return err },
	}
	for name, check := range checks {
		t.Run(name, func(t *testing.T) {
			if err := check(); err != nil {
				t.Fatal(err)
			}
		})
	}

	apps, err := s.Application.List(ctx)
	if err != nil || len(*apps) == 0 {
		return
	}
	uuid := (*apps)[0].UUID
	t.Run("application get", func(t *testing.T) {
		if _, err := s.Application.Get(ctx, uuid); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("application envs", func(t *testing.T) {
		if _, err := s.Application.ListEnvs(ctx, uuid); err != nil {
			t.Fatal(err)
		}
	})
}
