package lcl

import (
	"reflect"
	"runtime/debug"
	"strings"
	"sync"
)

// unknownVersion is reported when the module version cannot be determined.
const unknownVersion = "dev"

// EngineVersion returns the version of this library without the leading "v"
// (for example "1.2.0", or a pseudo-version such as
// "1.2.1-0.20261201120000-abcdef123456+dirty"), or "dev" when it is unknown.
//
// The version is never hard-coded; it comes from the Go build information:
//
//   - When the package is imported as a dependency, it is the module version
//     (the git tag) that "go get" fetched.
//   - When it is built inside its own repository, Go 1.24 and later stamp the
//     main module version from VCS tags, falling back to a pseudo-version and
//     a "+dirty" suffix for untagged or modified trees. Builds without VCS
//     data report "(devel)", which is mapped to "dev".
//
// To cut a release, tag the repository: git tag vX.Y.Z && git push --tags.
func EngineVersion() string { return engineVersion() }

// engineVersion resolves the version from the build information once.
var engineVersion = sync.OnceValue(func() string {
	info, ok := debug.ReadBuildInfo()
	return resolveVersion(info, ok, reflect.TypeOf(Program{}).PkgPath())
})

// VersionString returns the banner reported by the LCL VERSION() builtin:
// "LCL <EngineVersion> - Layrz SDK Runtime".
func VersionString() string { return banner() }

// banner computes the VERSION() text once.
var banner = sync.OnceValue(func() string {
	return "LCL " + EngineVersion() + " - Layrz SDK Runtime"
})

// resolveVersion finds the module that contains pkgPath in info (the main
// module first, then the dependencies) and returns its version without the
// leading "v". A replaced dependency reports its replacement's version when
// that is set. It returns "dev" when the module is not found or its version is
// empty or "(devel)".
func resolveVersion(info *debug.BuildInfo, ok bool, pkgPath string) string {
	if !ok || info == nil {
		return unknownVersion
	}
	if containsPkg(info.Main.Path, pkgPath) {
		return cleanVersion(info.Main.Version)
	}
	for _, m := range info.Deps {
		if m == nil || !containsPkg(m.Path, pkgPath) {
			continue
		}
		if m.Replace != nil && m.Replace.Version != "" {
			return cleanVersion(m.Replace.Version)
		}
		return cleanVersion(m.Version)
	}
	return unknownVersion
}

// containsPkg reports whether pkgPath is modPath or lies beneath it.
func containsPkg(modPath, pkgPath string) bool {
	return modPath != "" && (pkgPath == modPath || strings.HasPrefix(pkgPath, modPath+"/"))
}

// cleanVersion strips the leading "v" and maps empty and "(devel)" to "dev".
func cleanVersion(v string) string {
	if v == "" || v == "(devel)" {
		return unknownVersion
	}
	return strings.TrimPrefix(v, "v")
}
