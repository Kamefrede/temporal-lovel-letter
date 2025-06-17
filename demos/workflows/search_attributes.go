package workflows

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

var (
	Progress    = temporal.NewSearchAttributeKeyKeyword("Progress")
	PriorityKey = temporal.NewSearchAttributeKeyKeyword("Priority")
	RegionKey   = temporal.NewSearchAttributeKeyKeyword("Region")
	OwnerKey    = temporal.NewSearchAttributeKeyKeyword("Owner")
)

func SearchAttributesWorkflow(ctx workflow.Context) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("SearchAttributesWorkflow started")

	_ = workflow.UpsertTypedSearchAttributes(ctx,
		Progress.ValueSet("processing"),
	)

	_ = workflow.Sleep(ctx, 5*time.Second)

	_ = workflow.UpsertTypedSearchAttributes(ctx,
		Progress.ValueSet("done"),
	)

	return nil
}
