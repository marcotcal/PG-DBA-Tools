/*******************************************************************************
   PGDBATOOLS AGENT

   START  : 2026-08-06
   AUTHOR : Marco Túlio Castro
********************************************************************************/

package scheduler

import (
	"context"
	"fmt"
	"log"
	"pgdbagent/internal/config"
	"strconv"
	"time"
)

func Start(ctx context.Context, cfg *config.Config) {

	interval, err := strconv.Atoi(cfg.Agent.Interval)
	if err != nil {
		log.Fatal(err)
	}

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Stopping scheduler...")
			return

		case <-ticker.C:
			// Execute metrics

		}
	}
}
