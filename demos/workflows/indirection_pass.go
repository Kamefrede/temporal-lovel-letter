package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// This workflow passes workflowcheck because the non-deterministic
// call (time.Now) is NOT hidden behind an interface.

func IndirectionPassWorkflow(ctx workflow.Context) error {
	// workflowcheck catches this: time.Now() is called directly
	// in workflow code, so it flags it as non-deterministic.
	// _ = time.Now() // uncommenting this would fail workflowcheck
	_ = workflow.Sleep(ctx, 2*time.Second)

	return nil
}
