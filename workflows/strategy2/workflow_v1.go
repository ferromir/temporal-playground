package strategy2

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// SubscriptionInput represents the input to the subscription workflow
type SubscriptionInput struct {
	SubscriptionID string
	BillingCycles  int // How many billing cycles to run (for demo purposes)
}

// SubscriptionWorkflowV1 demonstrates Strategy 2: Create New Workflow Version
// This is VERSION 1 of the subscription workflow with simple flat-rate billing
//
// Migration Strategy: When major changes are needed (tiered pricing), create V2
// and let V1 workflows finish naturally. Both versions run simultaneously.
func SubscriptionWorkflowV1(ctx workflow.Context, input SubscriptionInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting subscription workflow V1", "SubscriptionID", input.SubscriptionID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	for cycle := 1; cycle <= input.BillingCycles; cycle++ {
		logger.Info("Processing billing cycle", "cycle", cycle)

		// Check usage
		var usage float64
		err := workflow.ExecuteActivity(ctx, activities.CheckUsage, input.SubscriptionID).Get(ctx, &usage)
		if err != nil {
			return err
		}

		// Calculate bill using V1 simple billing
		var amount float64
		err = workflow.ExecuteActivity(ctx, activities.CalculateSimpleBill, input.SubscriptionID, usage).Get(ctx, &amount)
		if err != nil {
			return err
		}

		// Send invoice
		err = workflow.ExecuteActivity(ctx, activities.SendInvoice, input.SubscriptionID, amount).Get(ctx, nil)
		if err != nil {
			return err
		}

		// Process payment
		err = workflow.ExecuteActivity(ctx, activities.ProcessSubscriptionPayment, input.SubscriptionID, amount).Get(ctx, nil)
		if err != nil {
			return err
		}

		logger.Info("Billing cycle complete", "cycle", cycle, "amount", amount)

		// Wait for next billing cycle (simulated - using seconds instead of months)
		if cycle < input.BillingCycles {
			logger.Info("Waiting for next billing cycle")
			workflow.Sleep(ctx, 15*time.Second)
		}
	}

	logger.Info("Subscription workflow V1 completed")
	return nil
}
