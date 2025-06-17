package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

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

	w := worker.New(c, "demo-task-queue", worker.Options{})

	w.RegisterWorkflow(workflows.GoroutineWorkflow)
	w.RegisterWorkflow(workflows.SearchAttributesWorkflow)
	w.RegisterWorkflow(workflows.IndirectionPassWorkflow)
	w.RegisterWorkflow(workflows.IndirectionFailWorkflow)
	w.RegisterActivity(workflows.SayHello)

	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker:", err)
	}
}
