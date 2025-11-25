package strategy6

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// ApprovalInput represents the input to the approval workflow
type ApprovalInput struct {
	ApprovalID string
	Approvers  []string
}

// StateMachineWorkflow demonstrates Strategy 6: Redesign for Easy Migrations
//
// This pattern stores ALL mutable state externally and uses short workflow chains.
// The workflow itself contains minimal logic - just orchestration.
//
// Benefits:
// - Easy to change workflow logic without migration
// - No large workflow histories
// - State survives workflow updates
// - Can freely modify business logic in activities
//
// The workflow uses ContinueAsNew to reset history every iteration.
func StateMachineWorkflow(ctx workflow.Context, input ApprovalInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting approval workflow", "ApprovalID", input.ApprovalID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	// Get current state from external storage
	storage := GetStorage()
	state, err := storage.GetState(input.ApprovalID)

	// If state doesn't exist, initialize it
	if err != nil || state == nil {
		logger.Info("Initializing new approval")
		err = workflow.ExecuteActivity(ctx, activities.InitializeApproval, input.ApprovalID, input.Approvers).Get(ctx, nil)
		if err != nil {
			return err
		}
		state, _ = storage.GetState(input.ApprovalID)
	}

	logger.Info("Current state", "step", state.CurrentStep, "approved_count", len(state.ApprovedBy))

	// Update iteration count
	err = workflow.ExecuteActivity(ctx, activities.UpdateIteration, input.ApprovalID).Get(ctx, nil)
	if err != nil {
		return err
	}

	// Process next approver (minimal workflow logic, all business logic in activities/storage)
	if len(state.ApprovedBy) < len(state.Approvers) {
		nextApprover := state.Approvers[len(state.ApprovedBy)]

		// Request approval
		err = workflow.ExecuteActivity(ctx, activities.RequestApproval, input.ApprovalID, nextApprover).Get(ctx, nil)
		if err != nil {
			return err
		}

		logger.Info("Waiting for approval", "approver", nextApprover)
		workflow.Sleep(ctx, 10*time.Second)

		// Simulate approval received (in real scenario, this would be a signal)
		err = workflow.ExecuteActivity(ctx, activities.RecordApproval, input.ApprovalID, nextApprover).Get(ctx, nil)
		if err != nil {
			return err
		}

		logger.Info("Approval received", "approver", nextApprover)

		// Continue as new to reset workflow history
		// This keeps histories short and makes migrations trivial
		return workflow.NewContinueAsNewError(ctx, StateMachineWorkflow, input)
	}

	// All approvals received
	logger.Info("All approvals received, finalizing")
	err = workflow.ExecuteActivity(ctx, activities.FinalizeApproval, input.ApprovalID).Get(ctx, nil)
	if err != nil {
		return err
	}

	logger.Info("Approval workflow completed successfully")
	return nil
}

// GetApprovalStatus is a query handler to check approval status
func GetApprovalStatus(approvalID string) (*ApprovalState, error) {
	storage := GetStorage()
	return storage.GetState(approvalID)
}
