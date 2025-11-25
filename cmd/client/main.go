package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.temporal.io/sdk/client"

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

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n========================================")
		fmt.Println("Temporal Workflow Migration Strategies")
		fmt.Println("========================================")
		fmt.Println("\nSelect a strategy to demo:")
		fmt.Println("1. Backwards-Compatible Changes (GetVersion)")
		fmt.Println("2. New Workflow Version (V1 & V2)")
		fmt.Println("3. Force Complete + Rerun-As-New")
		fmt.Println("4. External Signal Migration")
		fmt.Println("5. Terminate + Start New")
		fmt.Println("6. Redesign Pattern (External State)")
		fmt.Println("0. Exit")
		fmt.Print("\nEnter choice: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			demoStrategy1(c)
		case "2":
			demoStrategy2(c)
		case "3":
			demoStrategy3(c)
		case "4":
			demoStrategy4(c)
		case "5":
			demoStrategy5(c)
		case "6":
			demoStrategy6(c)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice, please try again")
		}
	}
}

func demoStrategy1(c client.Client) {
	fmt.Println("\n--- Strategy 1: Backwards-Compatible Changes ---")
	fmt.Println("Starting order processing workflow...")
	fmt.Println("This workflow uses GetVersion() to add fraud detection while maintaining compatibility.")

	workflowID := fmt.Sprintf("order-%d", time.Now().Unix())
	options := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: "migration-strategies",
	}

	input := strategy1.OrderInput{
		OrderID: workflowID,
		Amount:  99.99,
	}

	we, err := c.ExecuteWorkflow(context.Background(), options, strategy1.OrderProcessingWorkflow, input)
	if err != nil {
		log.Printf("Error starting workflow: %v\n", err)
		return
	}

	fmt.Printf("Workflow started: WorkflowID=%s, RunID=%s\n", we.GetID(), we.GetRunID())
	fmt.Println("View in Temporal UI: http://localhost:8080")
	fmt.Println("\nNote: New workflows will include fraud detection, old ones won't.")
}

func demoStrategy2(c client.Client) {
	fmt.Println("\n--- Strategy 2: New Workflow Version ---")
	fmt.Println("Choose version:")
	fmt.Println("1. Start V1 (simple billing)")
	fmt.Println("2. Start V2 (tiered billing)")
	fmt.Print("Choice: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(input)

	workflowID := fmt.Sprintf("subscription-%d", time.Now().Unix())
	options := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: "migration-strategies",
	}

	subInput := strategy2.SubscriptionInput{
		SubscriptionID: workflowID,
		BillingCycles:  3,
	}

	var we client.WorkflowRun
	var err error

	switch choice {
	case "1":
		fmt.Println("Starting Subscription Workflow V1...")
		we, err = c.ExecuteWorkflow(context.Background(), options, strategy2.SubscriptionWorkflowV1, subInput)
	case "2":
		fmt.Println("Starting Subscription Workflow V2...")
		we, err = c.ExecuteWorkflow(context.Background(), options, strategy2.SubscriptionWorkflowV2, subInput)
	default:
		fmt.Println("Invalid choice")
		return
	}

	if err != nil {
		log.Printf("Error starting workflow: %v\n", err)
		return
	}

	fmt.Printf("Workflow started: WorkflowID=%s, RunID=%s\n", we.GetID(), we.GetRunID())
	fmt.Println("View in Temporal UI: http://localhost:8080")
	fmt.Println("\nNote: Both versions can run simultaneously. Old subscriptions stay on V1.")
}

func demoStrategy3(c client.Client) {
	fmt.Println("\n--- Strategy 3: Force Complete + Rerun-As-New ---")
	fmt.Println("Choose workflow version:")
	fmt.Println("1. Start OLD workflow (will migrate mid-run)")
	fmt.Println("2. Start NEW workflow directly")
	fmt.Print("Choice: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(input)

	workflowID := fmt.Sprintf("pipeline-%d", time.Now().Unix())
	options := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: "migration-strategies",
	}

	var we client.WorkflowRun
	var err error

	switch choice {
	case "1":
		fmt.Println("Starting OLD pipeline workflow (will auto-migrate)...")
		pipelineInput := strategy3.PipelineInput{
			PipelineID:       workflowID,
			StartTime:        time.Now(),
			BatchesToProcess: 5,
			MigrateToNew:     true, // Trigger migration after first batch
		}
		we, err = c.ExecuteWorkflow(context.Background(), options, strategy3.DataPipelineWorkflowOld, pipelineInput)
	case "2":
		fmt.Println("Starting NEW pipeline workflow...")
		pipelineInput := strategy3.PipelineInput{
			PipelineID:       workflowID,
			StartTime:        time.Now(),
			BatchesToProcess: 5,
			MigrateToNew:     false,
		}
		we, err = c.ExecuteWorkflow(context.Background(), options, strategy3.DataPipelineWorkflowNew, pipelineInput)
	default:
		fmt.Println("Invalid choice")
		return
	}

	if err != nil {
		log.Printf("Error starting workflow: %v\n", err)
		return
	}

	fmt.Printf("Workflow started: WorkflowID=%s, RunID=%s\n", we.GetID(), we.GetRunID())
	fmt.Println("View in Temporal UI: http://localhost:8080")
	fmt.Println("\nNote: Watch the UI - OLD workflow will ContinueAsNew to NEW workflow!")
}

func demoStrategy4(c client.Client) {
	fmt.Println("\n--- Strategy 4: External Signal Migration ---")
	fmt.Println("Choose action:")
	fmt.Println("1. Start campaign workflow")
	fmt.Println("2. Send migration signal to running workflow")
	fmt.Print("Choice: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(input)

	switch choice {
	case "1":
		workflowID := fmt.Sprintf("campaign-%d", time.Now().Unix())
		options := client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: "migration-strategies",
		}

		campaignInput := strategy4.CampaignInput{
			CampaignID:  workflowID,
			TotalBatches: 5,
		}

		we, err := c.ExecuteWorkflow(context.Background(), options, strategy4.CampaignWorkflow, campaignInput)
		if err != nil {
			log.Printf("Error starting workflow: %v\n", err)
			return
		}

		fmt.Printf("Campaign workflow started: WorkflowID=%s\n", we.GetID())
		fmt.Println("You can now send a migration signal using option 2")
		fmt.Println("View in Temporal UI: http://localhost:8080")

	case "2":
		fmt.Print("Enter workflow ID to migrate: ")
		workflowIDInput, _ := reader.ReadString('\n')
		workflowID := strings.TrimSpace(workflowIDInput)

		signal := strategy4.MigrationSignal{
			NewCampaignLogic: true,
		}

		err := c.SignalWorkflow(context.Background(), workflowID, "", "MigrateWorkflow", signal)
		if err != nil {
			log.Printf("Error sending signal: %v\n", err)
			return
		}

		fmt.Printf("Migration signal sent to workflow %s\n", workflowID)
		fmt.Println("Check Temporal UI to see the workflow migrate via ContinueAsNew")

	default:
		fmt.Println("Invalid choice")
	}
}

func demoStrategy5(c client.Client) {
	fmt.Println("\n--- Strategy 5: Terminate + Start New ---")
	fmt.Println("WARNING: This strategy is DANGEROUS - only for stateless workflows!")
	fmt.Println("\nChoose action:")
	fmt.Println("1. Start health check workflow")
	fmt.Println("2. Terminate and restart workflow (with state reconstruction)")
	fmt.Print("Choice: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(input)

	switch choice {
	case "1":
		workflowID := fmt.Sprintf("health-check-%d", time.Now().Unix())
		options := client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: "migration-strategies",
		}

		healthInput := strategy5.HealthCheckInput{
			WorkflowID:    workflowID,
			CheckInterval: 8 * time.Second,
			MaxChecks:     10,
		}

		we, err := c.ExecuteWorkflow(context.Background(), options, strategy5.HealthCheckWorkflow, healthInput)
		if err != nil {
			log.Printf("Error starting workflow: %v\n", err)
			return
		}

		fmt.Printf("Health check workflow started: WorkflowID=%s\n", we.GetID())
		fmt.Println("State is being saved to external storage")
		fmt.Println("View in Temporal UI: http://localhost:8080")

	case "2":
		fmt.Print("Enter workflow ID to terminate and restart: ")
		workflowIDInput, _ := reader.ReadString('\n')
		workflowID := strings.TrimSpace(workflowIDInput)

		// Terminate old workflow
		fmt.Printf("Terminating workflow %s...\n", workflowID)
		err := c.TerminateWorkflow(context.Background(), workflowID, "", "Migration to new version")
		if err != nil {
			log.Printf("Error terminating workflow: %v\n", err)
			return
		}

		// Reconstruct state from external storage
		fmt.Println("Reconstructing state from external storage...")
		state, err := strategy5.ReconstructHealthCheckState(workflowID)
		if err != nil {
			log.Printf("Error reconstructing state: %v\n", err)
			return
		}

		fmt.Printf("Previous state: %d checks performed, last status: %s\n", state.CheckCount, state.Status)

		// Start new workflow with same ID
		newWorkflowID := workflowID + "-migrated"
		options := client.StartWorkflowOptions{
			ID:        newWorkflowID,
			TaskQueue: "migration-strategies",
		}

		healthInput := strategy5.HealthCheckInput{
			WorkflowID:    workflowID, // Use same ID for storage continuity
			CheckInterval: 8 * time.Second,
			MaxChecks:     10,
		}

		we, err := c.ExecuteWorkflow(context.Background(), options, strategy5.HealthCheckWorkflow, healthInput)
		if err != nil {
			log.Printf("Error starting new workflow: %v\n", err)
			return
		}

		fmt.Printf("New workflow started: WorkflowID=%s\n", we.GetID())
		fmt.Println("Workflow will continue from reconstructed state")

	default:
		fmt.Println("Invalid choice")
	}
}

func demoStrategy6(c client.Client) {
	fmt.Println("\n--- Strategy 6: Redesign Pattern (Best Practice) ---")
	fmt.Println("This pattern uses external state and short workflow chains.")
	fmt.Println("Starting approval workflow...")

	workflowID := fmt.Sprintf("approval-%d", time.Now().Unix())
	options := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: "migration-strategies",
	}

	approvalInput := strategy6.ApprovalInput{
		ApprovalID: workflowID,
		Approvers:  []string{"manager", "director", "vp"},
	}

	we, err := c.ExecuteWorkflow(context.Background(), options, strategy6.StateMachineWorkflow, approvalInput)
	if err != nil {
		log.Printf("Error starting workflow: %v\n", err)
		return
	}

	fmt.Printf("Approval workflow started: WorkflowID=%s\n", we.GetID())
	fmt.Println("View in Temporal UI: http://localhost:8080")
	fmt.Println("\nNote: This workflow uses ContinueAsNew after each approval to keep history short.")
	fmt.Println("All state is stored externally, making future migrations trivial!")
}
