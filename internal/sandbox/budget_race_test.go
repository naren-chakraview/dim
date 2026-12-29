//go:build race

package sandbox

import "time"

// instantiateBudget with the race detector, which makes a call about 7 times slower. This only catches a call
// that has become drastically slower. The budget itself is in budget_test.go, for a run without the detector.
const instantiateBudget = 10 * time.Millisecond
