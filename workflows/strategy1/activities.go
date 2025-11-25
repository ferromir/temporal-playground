package strategy1

import (
	"context"
	"fmt"
)

type Activities struct{}

func (a *Activities) ValidateOrder(ctx context.Context, orderID string) (string, error) {
	fmt.Printf("Validating order %s\n", orderID)
	return fmt.Sprintf("Order %s validated", orderID), nil
}

func (a *Activities) ProcessPayment(ctx context.Context, orderID string, amount float64) (string, error) {
	fmt.Printf("Processing payment for order %s: $%.2f\n", orderID, amount)
	return fmt.Sprintf("Payment processed: $%.2f", amount), nil
}

func (a *Activities) CheckFraud(ctx context.Context, orderID string) (string, error) {
	fmt.Printf("Running fraud detection for order %s\n", orderID)
	return "Fraud check passed", nil
}

func (a *Activities) FulfillOrder(ctx context.Context, orderID string) (string, error) {
	fmt.Printf("Fulfilling order %s\n", orderID)
	return fmt.Sprintf("Order %s fulfilled", orderID), nil
}
