package strategy2

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// SubscriptionWorkflowV2 demonstrates Strategy 2: Create New Workflow Version
// This is VERSION 2 of the subscription workflow with tiered pricing
//
// Changes from V1:
// - Uses tiered billing instead of flat rate
// - Includes overage charges
//
// Both V1 and V2 run simultaneously. Old subscriptions continue on V1,
// new subscriptions start on V2.
func SubscriptionWorkflowV2(ctx workflow.Context, input SubscriptionInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting subscription workflow V2", "SubscriptionID", input.SubscriptionID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	for cycle := 1; cycle <= input.BillingCycles; cycle++ {
		logger.Info("Processing billing cycle (V2 with tiered pricing)", "cycle", cycle)

		// Check usage
		var usage float64
		err := workflow.ExecuteActivity(ctx, activities.CheckUsage, input.SubscriptionID).Get(ctx, &usage)
		if err != nil {
			return err
		}

		// Calculate bill using V2 tiered billing
		var amount float64
		err = workflow.ExecuteActivity(ctx, activities.CalculateTieredBill, input.SubscriptionID, usage).Get(ctx, &amount)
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

		logger.Info("Billing cycle complete (V2)", "cycle", cycle, "amount", amount)

		// Wait for next billing cycle
		if cycle < input.BillingCycles {
			logger.Info("Waiting for next billing cycle")
			workflow.Sleep(ctx, 15*time.Second)
		}
	}

	logger.Info("Subscription workflow V2 completed")
	return nil
}
