package worker

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/suber66/ap_1_assignment_2/internal/store"
)

func Worker(wg *sync.WaitGroup, ctx context.Context, s *store.Store[string, string], requests *atomic.Int64) {
	ticker := time.NewTicker(5 * time.Second)

	go func() {
		defer wg.Done()
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				req := requests.Load()
				keys := len(s.Snapshot())

				fmt.Printf("StatsWorker: requests: %d, keys: %d\n", req, keys)
			case <-ctx.Done():
				return
			}
		}
	}()
}
