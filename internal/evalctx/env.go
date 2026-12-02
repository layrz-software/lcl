package evalctx

import (
	"math/rand/v2"
	"time"

	"github.com/dlclark/regexp2"
	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/cache"
)

// Caches holds the bounded caches owned by one compiled program.
type Caches struct {
	// Regexes caches compiled regular expressions by pattern.
	Regexes *cache.Bounded[*regexp2.Regexp]
	// Zones caches resolved time zones by IANA name.
	Zones *cache.Bounded[*time.Location]
}

// NewCaches returns empty caches with the engine's size limits.
func NewCaches() *Caches {
	return &Caches{
		Regexes: cache.New[*regexp2.Regexp](256),
		Zones:   cache.New[*time.Location](128),
	}
}

// Compat selects the behaviours in which a program follows the Python LCL
// engine instead of this library's documented defaults. The zero value is the
// default behaviour. It is fixed when a program is compiled, so a program never
// mixes modes. Add a field here for each further compatible behaviour.
type Compat struct {
	// SearchFirst makes CONTAINS, STARTS_WITH and ENDS_WITH take (search,
	// value) as the Python engine does, instead of (value, search).
	SearchFirst bool
}

// Env is the per-evaluation state handed to every builtin through the
// Starlark thread locals.
type Env struct {
	// C is the caller-supplied evaluation context; never nil.
	C *Context
	// Caches are the program-level caches.
	Caches *Caches
	// Version is the text returned by VERSION().
	Version string
	// Compat holds the compatibility behaviours of the running program.
	Compat Compat
}

// key is the thread-local key under which the *Env is stored.
const key = "lcl.env"

// Attach stores e in the thread locals of th.
func Attach(th *starlark.Thread, e *Env) { th.SetLocal(key, e) }

// From returns the Env attached to th, if any.
func From(th *starlark.Thread) (*Env, bool) {
	e, ok := th.Local(key).(*Env)
	return e, ok
}

// Now returns the evaluation clock.
func (e *Env) Now() time.Time {
	if e.C.Now != nil {
		return e.C.Now()
	}
	return time.Now()
}

// Float64 returns a random float in [0,1) from the configured source.
func (e *Env) Float64() float64 {
	if e.C.Rand != nil {
		return e.C.Rand.Float64()
	}
	return rand.Float64()
}

// Int64N returns a random int in [0,n) from the configured source.
func (e *Env) Int64N(n int64) int64 {
	if e.C.Rand != nil {
		return e.C.Rand.Int64N(n)
	}
	return rand.Int64N(n)
}
