package api

import (
	"testing"

	"github.com/0x2alx/gigg/internal/config"
	"github.com/0x2alx/gigg/internal/store"
)

// TestStaleRunLimitOverRunTimeout: the server closes a run with no heartbeat after GIGG_STALE_RUN_HOURS,
// so its lowest allowed value must stay above the longest run timeout a gig may ask for; otherwise a
// long, quiet but healthy run could be closed as interrupted.
func TestStaleRunLimitOverRunTimeout(t *testing.T) {
	if config.MinStaleRunHours*60 <= store.RunTimeoutMax {
		t.Fatalf("MinStaleRunHours %d h is not over the longest run timeout, %d min", config.MinStaleRunHours, store.RunTimeoutMax)
	}
}
