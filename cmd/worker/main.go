package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"temporal-playground/workflows/strategy1"
	"temporal-playground/workflows/strategy2"
	"temporal-playground/workflows/strategy3"
	"temporal-playground/workflows/strategy4"
	"temporal-playground/workflows/strategy5"
	"temporal-playground/workflows/strategy6"
)

func main() {
	// Create Temporal client
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatalln("Unable to create Temporal client", err)
	}
	defer c.Close()

	// Create worker
	w := worker.New(c, "migration-strategies", worker.Options{})

	// Register Strategy 1: Backwards-Compatible Changes
	w.RegisterWorkflow(strategy1.OrderProcessingWorkflow)
	w.RegisterActivity(&strategy1.Activities{})

	// Register Strategy 2: New Workflow Version (V1 and V2)
	w.RegisterWorkflow(strategy2.SubscriptionWorkflowV1)
	w.RegisterWorkflow(strategy2.SubscriptionWorkflowV2)
	w.RegisterActivity(&strategy2.Activities{})

	// Register Strategy 3: Force Complete + Rerun-As-New
	w.RegisterWorkflow(strategy3.DataPipelineWorkflowOld)
	w.RegisterWorkflow(strategy3.DataPipelineWorkflowNew)
	w.RegisterActivity(&strategy3.Activities{})

	// Register Strategy 4: External Signal Migration
	w.RegisterWorkflow(strategy4.CampaignWorkflow)
	w.RegisterActivity(&strategy4.Activities{})

	// Register Strategy 5: Terminate + Start New
	w.RegisterWorkflow(strategy5.HealthCheckWorkflow)
	w.RegisterActivity(&strategy5.Activities{})

	// Register Strategy 6: Redesign Pattern
	w.RegisterWorkflow(strategy6.StateMachineWorkflow)
	w.RegisterActivity(&strategy6.Activities{})

	log.Println("Worker started successfully!")
	log.Println("Listening for workflows on task queue: migration-strategies")
	log.Println("Press Ctrl+C to stop...")

	// Start listening to the task queue
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}
