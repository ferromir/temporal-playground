package strategy3

import (
	"context"
	"fmt"
	"time"
)

type Activities struct{}

func (a *Activities) FetchDataBatch(ctx context.Context, timestamp time.Time) (int, error) {
	recordCount := 42 // Simulated batch size
	fmt.Printf("Fetching data batch from timestamp %s: %d records\n", timestamp.Format(time.RFC3339), recordCount)
	return recordCount, nil
}

func (a *Activities) ProcessDataOldWay(ctx context.Context, recordCount int) error {
	fmt.Printf("Processing %d records using OLD logic (slow, inefficient)\n", recordCount)
	return nil
}

func (a *Activities) ProcessDataNewWay(ctx context.Context, recordCount int) error {
	fmt.Printf("Processing %d records using NEW logic (fast, optimized)\n", recordCount)
	return nil
}

func (a *Activities) SaveCheckpoint(ctx context.Context, timestamp time.Time) error {
	fmt.Printf("Saving checkpoint: %s\n", timestamp.Format(time.RFC3339))
	return nil
}
