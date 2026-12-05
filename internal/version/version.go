package version

import (
	"runtime/debug"
	"strings"
)

// Build-time parameters set via -ldflags
var Version = "v0.0.3"

// Codename for this release line. The counter rises once per release, so it
// is independent of the version's minor/patch numbers.
const Codename = "XX2"

// A user may install xcli using `go install github.com/getxeyronoxz/xcli@latest`.
// without -ldflags, in which case the version above is the default. As a
// workaround we use the embedded build version that *is* set when using
// `go install` (and is only set for `go install` and not for `go build`).
func init() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		// < go v1.18
		return
	}
	mainVersion := info.Main.Version
	if mainVersion == "" || mainVersion == "(devel)" {
		// bin not built using `go install`
		return
	}
	if Version == "v0.0.0" || Version == "unknown" {
		// bin built using `go install`, it carries the real version
		Version = mainVersion
	}
}

// String returns the version with a leading "v".
func String() string {
	v := strings.TrimSpace(Version)
	if v == "" || v == "unknown" {
		return "unknown"
	}
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	return v
}
