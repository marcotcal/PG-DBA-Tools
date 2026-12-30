package collector

import (
	"context"
	"errors"
	"pgdbagent/internal/db"
	"pgdbagent/internal/models"
)

type Collector struct {
	Databases *db.Databases
	Metrics   []models.Metrics
}

func (c *Collector) Collect(ctx context.Context, metric models.Metrics) error {

	collector := &Collector{}

	if len(collector.Databases.Databases) == 0 {
		return errors.New("No database configured!")
	}

	// Identifies the type of executor.
	// Executes the query or command.
	// Returns the result.

	return nil
}
