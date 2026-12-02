package lcl

// DefaultMaxSteps is the execution step budget applied to every evaluation
// unless overridden with [WithMaxSteps].
const DefaultMaxSteps uint64 = 100_000

// CompileOption customizes [Compile].
type CompileOption func(*compileConfig)

type compileConfig struct {
	maxSteps uint64
	noCache  bool
}

// newConfig applies opts on top of the defaults.
func newConfig(opts []CompileOption) compileConfig {
	cfg := compileConfig{maxSteps: DefaultMaxSteps}
	for _, o := range opts {
		o(&cfg)
	}
	return cfg
}

// WithoutCache makes [Compile] (and [Cache.Compile]) bypass the compile cache:
// the formula is compiled from scratch and the result is neither looked up nor
// stored.
func WithoutCache() CompileOption {
	return func(c *compileConfig) { c.noCache = true }
}

// WithMaxSteps sets the maximum number of Starlark execution steps a single
// [Program.Eval] call may consume. A value of 0 keeps [DefaultMaxSteps].
func WithMaxSteps(n uint64) CompileOption {
	return func(c *compileConfig) {
		if n > 0 {
			c.maxSteps = n
		}
	}
}
