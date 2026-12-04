package version

import "runtime/debug"

// Build-time parameters set via -ldflags
var Version = "v0.0.0"

// Codename for this release line.
const Codename = "XX1"

// A user may install pug using `go install github.com/getxeyronoxz/xcli@latest`.
// without -ldflags, in which case the version above is unset. As a workaround
// we use the embedded build version that *is* set when using `go install` (and
// is only set for `go install` and not for `go build`).
func init() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		// < go v1.18
		return
	}
	if Version != "unknown" {
		// An explicit version (default or -ldflags) always wins.
		return
	}
	mainVersion := info.Main.Version
	if mainVersion == "" || mainVersion == "(devel)" {
		// bin not built using `go install`
		return
	}
	// bin built using `go install`
	Version = mainVersion
}
