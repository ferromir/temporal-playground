package strategy5

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// HealthCheckInput represents the input to the health check workflow
type HealthCheckInput struct {
	WorkflowID    string
	CheckInterval time.Duration
	MaxChecks     int
}

// HealthCheckWorkflow demonstrates Strategy 5: Terminate + Start New
//
// WARNING: This strategy is DANGEROUS and should only be used for stateless workflows
// that can reconstruct their state from external storage.
//
// Migration: The client terminates the old workflow and starts a new one,
// reconstructing state from the external health monitoring database.
//
// Risks:
// - May lose in-flight work if not careful
// - Only suitable for workflows where all state is external
// - Requires careful coordination
func HealthCheckWorkflow(ctx workflow.Context, input HealthCheckInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting health check workflow", "WorkflowID", input.WorkflowID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	// Initialize or get existing state from external storage
	storage := GetHealthStorage()
	status, err := storage.GetStatus(input.WorkflowID)

	if err != nil || status == nil {
		// Initialize new monitoring
		logger.Info("Initializing new health monitor")
		err = workflow.ExecuteActivity(ctx, activities.InitializeHealthMonitor, input.WorkflowID).Get(ctx, nil)
		if err != nil {
			return err
		}
	} else {
		// Workflow was reconstructed from external state
		logger.Info("Resuming health monitor from external state",
			"previousChecks", status.CheckCount,
			"lastStatus", status.Status)
	}

	checksPerformed := 0

	for checksPerformed < input.MaxChecks {
		logger.Info("Performing health check", "check", checksPerformed+1)

		var healthStatus string
		err = workflow.ExecuteActivity(ctx, activities.PerformHealthCheck, input.WorkflowID).Get(ctx, &healthStatus)
		if err != nil {
			return err
		}

		if healthStatus == "unhealthy" {
			err = workflow.ExecuteActivity(ctx, activities.SendAlert, input.WorkflowID, "Service unhealthy").Get(ctx, nil)
			if err != nil {
				return err
			}
		}

		checksPerformed++

		// Wait for next check interval
		if checksPerformed < input.MaxChecks {
			logger.Info("Waiting for next health check")
			workflow.Sleep(ctx, input.CheckInterval)
		}
	}

	logger.Info("Health check workflow completed")
	return nil
}

// ReconstructHealthCheckState is a helper function used by the client
// to reconstruct workflow state from external storage when starting a new workflow
func ReconstructHealthCheckState(workflowID string) (*HealthStatus, error) {
	storage := GetHealthStorage()
	return storage.GetStatus(workflowID)
}
