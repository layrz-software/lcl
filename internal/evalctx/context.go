package evalctx

import (
	"math/rand/v2"
	"time"
)

// Context carries the per-evaluation data LCL functions read from. It is only
// read during evaluation; the maps must not be mutated concurrently with an
// evaluation that uses them.
type Context struct {
	// Payload holds the raw device parameters, keyed like "123456.temperature".
	Payload map[string]any
	// Sensors holds the current sensor values by slug.
	Sensors map[string]any
	// PreviousSensors holds the previously saved sensor values by slug.
	PreviousSensors map[string]any
	// CustomFields holds the asset custom fields (case-sensitive names).
	CustomFields map[string]any
	// PrimaryDevice is the primary device identifier; empty means none.
	PrimaryDevice string
	// TimeDifference is the number of seconds between the previous and the
	// current message.
	TimeDifference int64
	// Distance is the distance in meters traveled since the previous message.
	Distance float64
	// Now returns the current time for NOW(); nil means [time.Now].
	Now func() time.Time
	// Rand is the random source for RANDOM and RANDOM_INT; nil means the
	// package-level (goroutine-safe) source of math/rand/v2. A non-nil Rand is
	// not safe for concurrent use, so do not share one across concurrent
	// evaluations.
	Rand *rand.Rand
}
