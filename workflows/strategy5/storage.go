package strategy5

import (
	"fmt"
	"sync"
	"time"
)

// HealthStatus represents the health check state stored externally
type HealthStatus struct {
	WorkflowID      string
	LastCheckTime   time.Time
	Status          string
	CheckCount      int
	ConsecutiveFails int
}

// ExternalHealthStorage simulates an external monitoring database
// In production, this would be a real database that persists health check data
type ExternalHealthStorage struct {
	mu      sync.RWMutex
	statuses map[string]*HealthStatus
}

var globalHealthStorage = &ExternalHealthStorage{
	statuses: make(map[string]*HealthStatus),
}

func GetHealthStorage() *ExternalHealthStorage {
	return globalHealthStorage
}

func (s *ExternalHealthStorage) SaveStatus(status *HealthStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.statuses[status.WorkflowID] = status
	fmt.Printf("Saved health status for %s: %s (checks: %d)\n",
		status.WorkflowID, status.Status, status.CheckCount)
	return nil
}

func (s *ExternalHealthStorage) GetStatus(workflowID string) (*HealthStatus, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.statuses[workflowID]
	if !exists {
		return nil, fmt.Errorf("status not found for workflow %s", workflowID)
	}
	return status, nil
}

func (s *ExternalHealthStorage) RecordCheck(workflowID, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	hs, exists := s.statuses[workflowID]
	if !exists {
		return fmt.Errorf("status not found for workflow %s", workflowID)
	}

	hs.LastCheckTime = time.Now()
	hs.Status = status
	hs.CheckCount++

	if status == "unhealthy" {
		hs.ConsecutiveFails++
	} else {
		hs.ConsecutiveFails = 0
	}

	fmt.Printf("Recorded health check for %s: %s (total checks: %d)\n",
		workflowID, status, hs.CheckCount)
	return nil
}
