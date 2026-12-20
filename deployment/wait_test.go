package deployment

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/marconneves/coolify-sdk-go/client"
	"github.com/marconneves/coolify-sdk-go/models"
)

func sequence(t *testing.T, statuses ...string) (*DeploymentInstance, *int) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/deployments/d1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		s := statuses[min(hits, len(statuses)-1)]
		hits++
		fmt.Fprintf(w, `{"deployment_uuid":"d1","status":%q}`, s)
	}))
	t.Cleanup(srv.Close)
	return NewDeployment(client.New(srv.URL, "t")), &hits
}

func TestWaitFinished(t *testing.T) {
	d, hits := sequence(t, "queued", "in_progress", "finished")
	var seen []string
	res, err := d.Wait(context.Background(), "d1", &WaitOptions{Interval: time.Millisecond, OnUpdate: func(q *models.ApplicationDeploymentQueue) { seen = append(seen, *q.Status) }})
	if err != nil || *res.Status != "finished" || *hits != 3 || len(seen) != 3 {
		t.Fatalf("res=%v err=%v hits=%d seen=%v", res, err, *hits, seen)
	}
}

func TestWaitFailed(t *testing.T) {
	d, _ := sequence(t, "in_progress", "failed")
	_, err := d.Wait(context.Background(), "d1", &WaitOptions{Interval: time.Millisecond})
	var fe *DeploymentFailedError
	if !errors.As(err, &fe) || fe.Status != "failed" {
		t.Fatalf("err = %v", err)
	}
}

func TestWaitContext(t *testing.T) {
	d, _ := sequence(t, "in_progress")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := d.Wait(ctx, "d1", &WaitOptions{Interval: 5 * time.Millisecond}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}

func TestWaitAll(t *testing.T) {
	d, _ := sequence(t, "finished")
	id := "d1"
	if err := d.WaitAll(context.Background(), &DeployResponse{Deployments: []DeployResponseDeploymentsItem{{DeploymentUUID: &id}, {}}}, nil); err != nil {
		t.Fatal(err)
	}
}
