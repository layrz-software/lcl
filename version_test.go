package lcl

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	const pkg = "example.com/org/mod/lcl"
	dep := func(path, ver string, rep *debug.Module) *debug.Module {
		return &debug.Module{Path: path, Version: ver, Replace: rep}
	}
	tests := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{"main module", &debug.BuildInfo{Main: debug.Module{Path: "example.com/org/mod", Version: "v1.2.0"}}, true, "1.2.0"},
		{"main pseudo-version", &debug.BuildInfo{Main: debug.Module{Path: "example.com/org/mod", Version: "v1.2.1-0.20261201120000-abcdef123456+dirty"}}, true, "1.2.1-0.20261201120000-abcdef123456+dirty"},
		{"dependency", &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app", Version: "v9.9.9"},
			Deps: []*debug.Module{dep("example.com/other", "v0.1.0", nil), dep("example.com/org/mod", "v1.3.0", nil)},
		}, true, "1.3.0"},
		{"replaced dependency", &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app"},
			Deps: []*debug.Module{dep("example.com/org/mod", "v1.3.0", &debug.Module{Path: "example.com/fork/mod", Version: "v1.4.0"})},
		}, true, "1.4.0"},
		{"locally replaced dependency", &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app"},
			Deps: []*debug.Module{dep("example.com/org/mod", "v1.3.0", &debug.Module{Path: "../mod"})},
		}, true, "1.3.0"},
		{"devel main", &debug.BuildInfo{Main: debug.Module{Path: "example.com/org/mod", Version: "(devel)"}}, true, "dev"},
		{"empty version", &debug.BuildInfo{Main: debug.Module{Path: "example.com/org/mod"}}, true, "dev"},
		{"not found", &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app", Version: "v1.0.0"},
			Deps: []*debug.Module{dep("example.com/org/modx", "v2.0.0", nil)},
		}, true, "dev"},
		{"no build info", nil, false, "dev"},
		{"ok false", &debug.BuildInfo{Main: debug.Module{Path: "example.com/org/mod", Version: "v1.2.0"}}, false, "dev"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveVersion(tc.info, tc.ok, pkg); got != tc.want {
				t.Errorf("resolveVersion() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestVersionBuiltin(t *testing.T) {
	got, ok := evalWith(t, `VERSION()`, &Context{}).(string)
	if !ok {
		t.Fatal("VERSION() did not return a string")
	}
	const prefix, suffix = "LCL ", " - Layrz SDK Runtime"
	if !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, suffix) {
		t.Fatalf("VERSION() = %q, want %q...%q", got, prefix, suffix)
	}
	if mid := got[len(prefix) : len(got)-len(suffix)]; mid == "" || mid != EngineVersion() {
		t.Errorf("VERSION() middle = %q, want EngineVersion() %q", mid, EngineVersion())
	}
}

// TestResolveVersionRootPackage covers the layout where the package path equals
// the module path (the library lives at the repository root).
func TestResolveVersionRootPackage(t *testing.T) {
	const mod = "example.com/org/mod"
	tests := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{"main module", &debug.BuildInfo{Main: debug.Module{Path: mod, Version: "v1.2.0"}}, "1.2.0"},
		{"dependency", &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app"},
			Deps: []*debug.Module{{Path: mod, Version: "v1.5.0"}},
		}, "1.5.0"},
		{"replaced dependency", &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app"},
			Deps: []*debug.Module{{Path: mod, Version: "v1.5.0", Replace: &debug.Module{Path: "example.com/fork", Version: "v1.6.0"}}},
		}, "1.6.0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveVersion(tc.info, true, mod); got != tc.want {
				t.Errorf("resolveVersion() = %q, want %q", got, tc.want)
			}
		})
	}
}
