package strategy5

import (
	"context"
	"fmt"
	"math/rand"
)

type Activities struct{}

func (a *Activities) InitializeHealthMonitor(ctx context.Context, workflowID string) error {
	storage := GetHealthStorage()

	status := &HealthStatus{
		WorkflowID:      workflowID,
		Status:          "initializing",
		CheckCount:      0,
		ConsecutiveFails: 0,
	}

	return storage.SaveStatus(status)
}

func (a *Activities) PerformHealthCheck(ctx context.Context, workflowID string) (string, error) {
	// Simulate health check
	healthy := rand.Float32() > 0.2 // 80% chance of being healthy

	var status string
	if healthy {
		status = "healthy"
	} else {
		status = "unhealthy"
	}

	fmt.Printf("Health check for %s: %s\n", workflowID, status)

	storage := GetHealthStorage()
	err := storage.RecordCheck(workflowID, status)
	if err != nil {
		return "", err
	}

	return status, nil
}

func (a *Activities) SendAlert(ctx context.Context, workflowID, message string) error {
	fmt.Printf("ALERT for %s: %s\n", workflowID, message)
	return nil
}
