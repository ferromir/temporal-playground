package strategy3

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// DataPipelineWorkflowNew demonstrates Strategy 3: Force Complete + Rerun-As-New
// This is the NEW version of the workflow with optimized processing
//
// This workflow receives state transferred from the old workflow via ContinueAsNew.
// It starts with a clean history and uses the new efficient processing logic.
func DataPipelineWorkflowNew(ctx workflow.Context, input PipelineInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting data pipeline workflow (NEW)", "PipelineID", input.PipelineID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	currentTime := input.StartTime
	batchCount := 0

	for batchCount < input.BatchesToProcess {
		logger.Info("Processing batch (NEW optimized logic)", "batch", batchCount+1)

		// Fetch data
		var recordCount int
		err := workflow.ExecuteActivity(ctx, activities.FetchDataBatch, currentTime).Get(ctx, &recordCount)
		if err != nil {
			return err
		}

		// Process using new efficient method
		err = workflow.ExecuteActivity(ctx, activities.ProcessDataNewWay, recordCount).Get(ctx, nil)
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

		// Wait before next batch
		workflow.Sleep(ctx, 5*time.Second)
	}

	logger.Info("Data pipeline workflow (NEW) completed")
	return nil
}
