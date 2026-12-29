//go:build !race

package sandbox

import "time"

// instantiateBudget is the most a warm call may take, at the median.
const instantiateBudget = time.Millisecond
