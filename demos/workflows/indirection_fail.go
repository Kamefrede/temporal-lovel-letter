package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

type TimeProvider interface {
	Now() time.Time
}

type realTimeProvider struct{}

func (r *realTimeProvider) Now() time.Time {
	return time.Now()
}

func IndirectionFailWorkflow(ctx workflow.Context) error {
	logger := workflow.GetLogger(ctx)

	var provider TimeProvider = &realTimeProvider{}

	now := provider.Now()
	logger.Info("Current time", "time", now)

	_ = workflow.Sleep(ctx, 2*time.Second)

	return nil
}
