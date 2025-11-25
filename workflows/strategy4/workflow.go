package strategy4

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// CampaignInput represents the input to the campaign workflow
type CampaignInput struct {
	CampaignID  string
	TotalBatches int
}

// MigrationSignal represents the signal to trigger migration
type MigrationSignal struct {
	NewCampaignLogic bool
}

// CampaignWorkflow demonstrates Strategy 4: External Migration Signal + Continue-As-New
//
// This workflow listens for a "MigrateWorkflow" signal from operators.
// When received, it captures its state and uses ContinueAsNew to migrate.
//
// Benefits:
// - Operational control over when migrations happen
// - Can migrate workflows one-by-one or in batches
// - Workflow decides best time to migrate (between batches, not mid-operation)
func CampaignWorkflow(ctx workflow.Context, input CampaignInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting campaign workflow", "CampaignID", input.CampaignID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	// Setup signal channel for migration
	migrationChannel := workflow.GetSignalChannel(ctx, "MigrateWorkflow")

	// Setup campaign
	err := workflow.ExecuteActivity(ctx, activities.SetupCampaign, input.CampaignID).Get(ctx, nil)
	if err != nil {
		return err
	}

	batchCount := 0
	var migrationRequested bool

	for batchCount < input.TotalBatches {
		logger.Info("Processing email batch", "batch", batchCount+1)

		// Send email batch
		var emailsSent int
		err = workflow.ExecuteActivity(ctx, activities.SendEmailBatch, input.CampaignID, batchCount+1).Get(ctx, &emailsSent)
		if err != nil {
			return err
		}

		batchCount++

		// Wait and check for migration signal
		logger.Info("Waiting before next batch (checking for migration signal)")

		selector := workflow.NewSelector(ctx)

		// Listen for migration signal
		selector.AddReceive(migrationChannel, func(c workflow.ReceiveChannel, more bool) {
			var signal MigrationSignal
			c.Receive(ctx, &signal)
			logger.Info("Migration signal received!")
			migrationRequested = true
		})

		// Or wait for next batch timer
		timer := workflow.NewTimer(ctx, 10*time.Second)
		selector.AddFuture(timer, func(f workflow.Future) {
			logger.Info("Timer expired, continuing to next batch")
		})

		selector.Select(ctx)

		// If migration was requested, perform ContinueAsNew at a safe point
		if migrationRequested {
			logger.Info("Initiating migration via ContinueAsNew",
				"currentBatch", batchCount,
				"remainingBatches", input.TotalBatches-batchCount)

			// Capture state for new workflow
			newInput := CampaignInput{
				CampaignID:  input.CampaignID,
				TotalBatches: input.TotalBatches - batchCount, // Continue remaining batches
			}

			// ContinueAsNew with the same workflow but fresh history
			// In production, you might switch to a new workflow version here
			return workflow.NewContinueAsNewError(ctx, CampaignWorkflow, newInput)
		}
	}

	// Collect final metrics
	var metrics map[string]int
	err = workflow.ExecuteActivity(ctx, activities.CollectMetrics, input.CampaignID).Get(ctx, &metrics)
	if err != nil {
		return err
	}

	// Generate report
	err = workflow.ExecuteActivity(ctx, activities.GenerateReport, input.CampaignID).Get(ctx, nil)
	if err != nil {
		return err
	}

	logger.Info("Campaign workflow completed")
	return nil
}
