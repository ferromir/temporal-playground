package strategy3

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// PipelineInput represents the input to the data pipeline workflow
type PipelineInput struct {
	PipelineID       string
	StartTime        time.Time
	BatchesToProcess int // For demo: limit number of batches
	MigrateToNew     bool // Flag to trigger migration
}

// DataPipelineWorkflowOld demonstrates Strategy 3: Force Complete + Rerun-As-New
// This is the OLD version of the workflow with inefficient processing
//
// Migration Strategy: The workflow detects it needs migration, captures current state,
// and uses ContinueAsNew to start the new workflow with transferred state.
// This resets the workflow history.
func DataPipelineWorkflowOld(ctx workflow.Context, input PipelineInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting data pipeline workflow (OLD)", "PipelineID", input.PipelineID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	currentTime := input.StartTime
	batchCount := 0

	for batchCount < input.BatchesToProcess {
		logger.Info("Processing batch (OLD logic)", "batch", batchCount+1)

		// Fetch data
		var recordCount int
		err := workflow.ExecuteActivity(ctx, activities.FetchDataBatch, currentTime).Get(ctx, &recordCount)
		if err != nil {
			return err
		}

		// Process using old inefficient method
		err = workflow.ExecuteActivity(ctx, activities.ProcessDataOldWay, recordCount).Get(ctx, nil)
		if err != nil {
			return err
		}

		// Save checkpoint
		currentTime = currentTime.Add(5 * time.Second)
		err = workflow.ExecuteActivity(ctx, activities.SaveCheckpoint, currentTime).Get(ctx, nil)
		if err != nil {
			return err
		}

		batchCount++

		// Check if we should migrate to new workflow
		if input.MigrateToNew {
			logger.Info("Migration flag detected, migrating to new workflow version")

			// Capture current state to pass to new workflow
			newInput := PipelineInput{
				PipelineID:       input.PipelineID,
				StartTime:        currentTime, // Continue from where we left off
				BatchesToProcess: input.BatchesToProcess - batchCount,
				MigrateToNew:     false, // Don't re-migrate
			}

			// ContinueAsNew to the new workflow
			// This resets the history and starts fresh with new code
			return workflow.NewContinueAsNewError(ctx, DataPipelineWorkflowNew, newInput)
		}

		// Wait before next batch
		workflow.Sleep(ctx, 5*time.Second)
	}

	logger.Info("Data pipeline workflow (OLD) completed")
	return nil
}
