package strategy6

import (
	"fmt"
	"sync"
	"time"
)

// ApprovalState represents the state of an approval workflow
type ApprovalState struct {
	ApprovalID     string
	CurrentStep    string
	Approvers      []string
	ApprovedBy     []string
	Status         string
	LastUpdated    time.Time
	IterationCount int
}

// ExternalStorage simulates an external database for storing workflow state
// In production, this would be a real database (Postgres, DynamoDB, etc.)
type ExternalStorage struct {
	mu     sync.RWMutex
	states map[string]*ApprovalState
}

var globalStorage = &ExternalStorage{
	states: make(map[string]*ApprovalState),
}

func GetStorage() *ExternalStorage {
	return globalStorage
}

func (s *ExternalStorage) SaveState(state *ApprovalState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state.LastUpdated = time.Now()
	s.states[state.ApprovalID] = state
	fmt.Printf("Saved state for approval %s: step=%s, status=%s\n",
		state.ApprovalID, state.CurrentStep, state.Status)
	return nil
}

func (s *ExternalStorage) GetState(approvalID string) (*ApprovalState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	state, exists := s.states[approvalID]
	if !exists {
		return nil, fmt.Errorf("state not found for approval %s", approvalID)
	}
	return state, nil
}

func (s *ExternalStorage) UpdateStep(approvalID, step string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.states[approvalID]
	if !exists {
		return fmt.Errorf("state not found for approval %s", approvalID)
	}

	state.CurrentStep = step
	state.LastUpdated = time.Now()
	fmt.Printf("Updated step for approval %s: %s\n", approvalID, step)
	return nil
}

func (s *ExternalStorage) AddApprover(approvalID, approver string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.states[approvalID]
	if !exists {
		return fmt.Errorf("state not found for approval %s", approvalID)
	}

	state.ApprovedBy = append(state.ApprovedBy, approver)
	state.LastUpdated = time.Now()
	fmt.Printf("Added approver %s for approval %s\n", approver, approvalID)
	return nil
}

func (s *ExternalStorage) IncrementIteration(approvalID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.states[approvalID]
	if !exists {
		return fmt.Errorf("state not found for approval %s", approvalID)
	}

	state.IterationCount++
	state.LastUpdated = time.Now()
	fmt.Printf("Incremented iteration for approval %s: %d\n", approvalID, state.IterationCount)
	return nil
}
