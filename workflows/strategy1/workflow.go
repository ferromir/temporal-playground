package strategy1

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// OrderInput represents the input to the order processing workflow
type OrderInput struct {
	OrderID string
	Amount  float64
}

// OrderProcessingWorkflow demonstrates Strategy 1: Backwards-Compatible Workflow Changes
// This is the INITIAL version of the workflow (before migration)
//
// Migration Strategy: When we need to add a fraud detection step, we'll use workflow.GetVersion()
// to maintain backward compatibility. Old workflows will continue without fraud check,
// new workflows will include it.
func OrderProcessingWorkflow(ctx workflow.Context, input OrderInput) (string, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting order processing workflow", "OrderID", input.OrderID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities

	// Step 1: Validate order
	var validationResult string
	err := workflow.ExecuteActivity(ctx, activities.ValidateOrder, input.OrderID).Get(ctx, &validationResult)
	if err != nil {
		return "", err
	}
	logger.Info("Validation complete", "result", validationResult)

	// Wait a bit to simulate long-running workflow
	workflow.Sleep(ctx, 5*time.Second)

	// Step 2: Process payment
	var paymentResult string
	err = workflow.ExecuteActivity(ctx, activities.ProcessPayment, input.OrderID, input.Amount).Get(ctx, &paymentResult)
	if err != nil {
		return "", err
	}
	logger.Info("Payment complete", "result", paymentResult)

	// MIGRATION POINT: This is where we'll add fraud detection using GetVersion
	// For now, this is the original workflow without fraud detection

	// Check if we should run the new fraud detection logic
	// Version 1 (default): No fraud detection
	// Version 2: With fraud detection
	version := workflow.GetVersion(ctx, "add-fraud-detection", workflow.DefaultVersion, 2)

	if version == 2 {
		// NEW CODE: Fraud detection step
		logger.Info("Running fraud detection (new logic)")
		workflow.Sleep(ctx, 3*time.Second)

		var fraudResult string
		err = workflow.ExecuteActivity(ctx, activities.CheckFraud, input.OrderID).Get(ctx, &fraudResult)
		if err != nil {
			return "", err
		}
		logger.Info("Fraud check complete", "result", fraudResult)
	} else {
		// OLD CODE: Skip fraud detection
		logger.Info("Skipping fraud detection (old logic)")
	}

	workflow.Sleep(ctx, 5*time.Second)

	// Step 3: Fulfill order
	var fulfillmentResult string
	err = workflow.ExecuteActivity(ctx, activities.FulfillOrder, input.OrderID).Get(ctx, &fulfillmentResult)
	if err != nil {
		return "", err
	}
	logger.Info("Fulfillment complete", "result", fulfillmentResult)

	result := "Order " + input.OrderID + " completed successfully"
	logger.Info("Workflow complete", "result", result)
	return result, nil
}
