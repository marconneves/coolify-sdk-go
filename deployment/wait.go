package deployment

import (
	"context"
	"fmt"
	"time"

	"github.com/marconneves/coolify-sdk-go/models"
)

// Deployment statuses (ApplicationDeploymentStatus in Coolify).
const (
	StatusQueued          = "queued"
	StatusInProgress      = "in_progress"
	StatusFinished        = "finished"
	StatusFailed          = "failed"
	StatusCancelledByUser = "cancelled-by-user"
	StatusSkipped         = "skipped"
)

// IsTerminal reports whether a deployment status is final.
func IsTerminal(status string) bool {
	switch status {
	case StatusFinished, StatusFailed, StatusCancelledByUser, StatusSkipped:
		return true
	}
	return false
}

// DeploymentFailedError is returned by Wait when the deployment ends in a
// status other than finished. Deployment holds the last state, logs included.
type DeploymentFailedError struct {
	UUID       string
	Status     string
	Deployment *models.ApplicationDeploymentQueue
}

func (e *DeploymentFailedError) Error() string {
	return fmt.Sprintf("coolify: deployment %s ended with status %q", e.UUID, e.Status)
}

// WaitOptions configures Wait.
type WaitOptions struct {
	// Interval between polls (default 3s).
	Interval time.Duration
	// OnUpdate, when set, is called with every polled state.
	OnUpdate func(*models.ApplicationDeploymentQueue)
}

// Wait polls the deployment until it reaches a final status. It returns the
// last state, and a *DeploymentFailedError when the status is not finished.
// Bound the wait with the context (context.WithTimeout).
func (x *DeploymentInstance) Wait(ctx context.Context, uuid string, opts *WaitOptions) (*models.ApplicationDeploymentQueue, error) {
	interval := 3 * time.Second
	var onUpdate func(*models.ApplicationDeploymentQueue)
	if opts != nil {
		if opts.Interval > 0 {
			interval = opts.Interval
		}
		onUpdate = opts.OnUpdate
	}
	for {
		d, err := x.Get(ctx, uuid)
		if err != nil {
			return nil, err
		}
		if onUpdate != nil {
			onUpdate(d)
		}
		status := ""
		if d.Status != nil {
			status = *d.Status
		}
		if IsTerminal(status) {
			if status != StatusFinished {
				return d, &DeploymentFailedError{UUID: uuid, Status: status, Deployment: d}
			}
			return d, nil
		}
		t := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			t.Stop()
			return d, ctx.Err()
		case <-t.C:
		}
	}
}

// WaitAll waits for every deployment started by Deploy and returns the first
// failure, if any.
func (x *DeploymentInstance) WaitAll(ctx context.Context, res *DeployResponse, opts *WaitOptions) error {
	if res == nil {
		return nil
	}
	for _, d := range res.Deployments {
		if d.DeploymentUUID == nil || *d.DeploymentUUID == "" {
			continue
		}
		if _, err := x.Wait(ctx, *d.DeploymentUUID, opts); err != nil {
			return err
		}
	}
	return nil
}
