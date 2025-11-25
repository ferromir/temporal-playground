package strategy4

import (
	"context"
	"fmt"
)

type Activities struct{}

func (a *Activities) SetupCampaign(ctx context.Context, campaignID string) error {
	fmt.Printf("Setting up campaign %s\n", campaignID)
	return nil
}

func (a *Activities) SendEmailBatch(ctx context.Context, campaignID string, batchNum int) (int, error) {
	emailsSent := 1000 // Simulated
	fmt.Printf("Campaign %s: Sending email batch %d (%d emails)\n", campaignID, batchNum, emailsSent)
	return emailsSent, nil
}

func (a *Activities) CollectMetrics(ctx context.Context, campaignID string) (map[string]int, error) {
	metrics := map[string]int{
		"sent":   5000,
		"opened": 2500,
		"clicks": 750,
	}
	fmt.Printf("Campaign %s metrics: %+v\n", campaignID, metrics)
	return metrics, nil
}

func (a *Activities) GenerateReport(ctx context.Context, campaignID string) error {
	fmt.Printf("Generating final report for campaign %s\n", campaignID)
	return nil
}
