package loop

import (
	"context"
	"log"
	"time"

	"github.com/BaaRai/airtex/internal/db"
)

// claimSweepLoop periodically returns this task's expired claims to the
// frontier (ARTEX claimSweepLoop learning: the claiming worker crashed or
// its process is gone; the startup reset alone would miss claims that were
// still live when the process started).
func (e *Engine) claimSweepLoop(ctx context.Context, t *Task) {
	ticker := time.NewTicker(db.ClaimHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n, err := e.d.ResetExpiredClaims(context.Background(), t.id)
			if err != nil {
				log.Printf("[airtex] task %d claim sweep: %v", t.id, err)
				continue
			}
			if n > 0 {
				log.Printf("[airtex] task %d: swept %d expired claim(s) back to the frontier", t.id, n)
				t.Notify() // work is claimable again — wake the pool
			}
		}
	}
}
