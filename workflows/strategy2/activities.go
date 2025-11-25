package strategy2

import (
	"context"
	"fmt"
)

type Activities struct{}

func (a *Activities) CheckUsage(ctx context.Context, subscriptionID string) (float64, error) {
	usage := 150.0 // Simulated usage
	fmt.Printf("Checking usage for subscription %s: %.2f units\n", subscriptionID, usage)
	return usage, nil
}

func (a *Activities) CalculateSimpleBill(ctx context.Context, subscriptionID string, usage float64) (float64, error) {
	// V1: Simple flat rate billing
	flatRate := 29.99
	fmt.Printf("V1: Calculating simple bill for %s: $%.2f\n", subscriptionID, flatRate)
	return flatRate, nil
}

func (a *Activities) CalculateTieredBill(ctx context.Context, subscriptionID string, usage float64) (float64, error) {
	// V2: Tiered pricing with overage charges
	baseRate := 29.99
	includedUsage := 100.0
	overageRate := 0.50

	var total float64
	if usage <= includedUsage {
		total = baseRate
	} else {
		overage := usage - includedUsage
		total = baseRate + (overage * overageRate)
	}

	fmt.Printf("V2: Calculating tiered bill for %s: base=$%.2f, usage=%.2f, total=$%.2f\n",
		subscriptionID, baseRate, usage, total)
	return total, nil
}

func (a *Activities) SendInvoice(ctx context.Context, subscriptionID string, amount float64) error {
	fmt.Printf("Sending invoice for %s: $%.2f\n", subscriptionID, amount)
	return nil
}

func (a *Activities) ProcessSubscriptionPayment(ctx context.Context, subscriptionID string, amount float64) error {
	fmt.Printf("Processing payment for subscription %s: $%.2f\n", subscriptionID, amount)
	return nil
}
