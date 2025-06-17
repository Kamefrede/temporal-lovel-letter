package workflows

import (
	"context"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/workflow"
)

func GoroutineWorkflow(ctx workflow.Context) error {
	ctx = workflow.WithScheduleToCloseTimeout(ctx, 1*time.Minute)

	workflow.Go(ctx, func(gCtx workflow.Context) {
		for i := 1; i <= 5; i++ {
			_ = workflow.Sleep(gCtx, 1*time.Second)
			_ = workflow.ExecuteActivity(ctx, SayHello).Get(gCtx, nil)
		}
	})

	for i := 1; i <= 5; i++ {
		_ = workflow.Sleep(ctx, 1*time.Second)
		_ = workflow.ExecuteActivity(ctx, SayHello).Get(ctx, nil)
	}

	return nil
}

func SayHello(ctx context.Context) error {
	logger := activity.GetLogger(ctx)

	logger.Info("Hello World!")

	return nil
}
