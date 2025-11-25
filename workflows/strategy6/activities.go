package strategy6

import (
	"context"
	"fmt"
)

type Activities struct{}

func (a *Activities) InitializeApproval(ctx context.Context, approvalID string, approvers []string) error {
	storage := GetStorage()

	state := &ApprovalState{
		ApprovalID:     approvalID,
		CurrentStep:    "initialized",
		Approvers:      approvers,
		ApprovedBy:     []string{},
		Status:         "pending",
		IterationCount: 0,
	}

	return storage.SaveState(state)
}

func (a *Activities) RequestApproval(ctx context.Context, approvalID, approver string) error {
	fmt.Printf("Requesting approval from %s for %s\n", approver, approvalID)
	storage := GetStorage()
	return storage.UpdateStep(approvalID, fmt.Sprintf("awaiting-%s", approver))
}

func (a *Activities) RecordApproval(ctx context.Context, approvalID, approver string) error {
	fmt.Printf("Recording approval from %s for %s\n", approver, approvalID)
	storage := GetStorage()
	return storage.AddApprover(approvalID, approver)
}

func (a *Activities) FinalizeApproval(ctx context.Context, approvalID string) error {
	fmt.Printf("Finalizing approval %s\n", approvalID)
	storage := GetStorage()

	state, err := storage.GetState(approvalID)
	if err != nil {
		return err
	}

	state.Status = "approved"
	state.CurrentStep = "completed"
	return storage.SaveState(state)
}

func (a *Activities) UpdateIteration(ctx context.Context, approvalID string) error {
	storage := GetStorage()
	return storage.IncrementIteration(approvalID)
}
