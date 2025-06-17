package main

import (
	"context"
	"fmt"
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"

	"xyz.kamefrede/temporal-talk/workflows"
)

func main() {
	c, err := client.Dial(client.Options{
		HostPort:  "localhost:7235",
		Namespace: "temporal-demo",
	})
	if err != nil {
		log.Fatalln("Unable to create Temporal client:", err)
	}
	defer c.Close()

	ctx := context.Background()

	// Start goroutine workflow
	_, err = c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        "demo-goroutine",
		TaskQueue: "demo-task-queue",
	}, workflows.GoroutineWorkflow)
	if err != nil {
		log.Println("Failed to start GoroutineWorkflow:", err)
	} else {
		fmt.Println("Started GoroutineWorkflow")
	}

	// Start search attributes workflow
	_, err = c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        "demo-search-attributes",
		TaskQueue: "demo-task-queue",
		TypedSearchAttributes: temporal.NewSearchAttributes(
			workflows.Progress.ValueSet("pending"),
			workflows.PriorityKey.ValueSet("high"),
			workflows.RegionKey.ValueSet("eu-west-1"),
			workflows.OwnerKey.ValueSet("platform-team"),
		),
	}, workflows.SearchAttributesWorkflow)
	if err != nil {
		log.Println("Failed to start SearchAttributesWorkflow:", err)
	} else {
		fmt.Println("Started SearchAttributesWorkflow")
	}

	// Start indirection pass workflow
	_, err = c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        "demo-indirection-pass",
		TaskQueue: "demo-task-queue",
	}, workflows.IndirectionPassWorkflow)
	if err != nil {
		log.Println("Failed to start IndirectionPassWorkflow:", err)
	} else {
		fmt.Println("Started IndirectionPassWorkflow")
	}

	// Start indirection fail workflow
	_, err = c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        "demo-indirection-fail",
		TaskQueue: "demo-task-queue",
	}, workflows.IndirectionFailWorkflow)
	if err != nil {
		log.Println("Failed to start IndirectionFailWorkflow:", err)
	} else {
		fmt.Println("Started IndirectionFailWorkflow")
	}

	fmt.Println("All demo workflows seeded.")
}
