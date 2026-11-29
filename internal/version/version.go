// Package version holds build metadata injected via ldflags.
//
// Example:
//
//	go build -ldflags "-X github.com/mab-go/golem/internal/version.Version=1.0.0 \
//	  -X github.com/mab-go/golem/internal/version.Commit=$(git rev-parse HEAD) \
//	  -X github.com/mab-go/golem/internal/version.Date=$(date -u +%Y-%m-%d)" ./cmd/golem
//
// A value the ldflags leave unset is filled from the build info Go records in
// every binary (see fillFromBuildInfo), so
// `go install github.com/mab-go/golem/cmd/golem@v1.0.0` reports v1.0.0 rather
// than 0.0.0.
package version

import (
	"fmt"
	"runtime/debug"
)

// The defaults below mean "not set by ldflags".
const (
	unsetVersion = "0.0.0"
	unsetCommit  = "0000000000000000000000000000000000000000"
	unsetDate    = "0000-00-00"
)

// Version is the release / semantic version string.
var Version = unsetVersion

// Commit is the full VCS revision (e.g. git SHA).
var Commit = unsetCommit

// Date is the build date in UTC (conventionally YYYY-MM-DD). When the ldflags
// leave it unset, it is the commit date from the build info, if Go recorded
// one.
var Date = unsetDate

// init runs before any package that imports version reads the variables,
// including the package-level cobra command in cmd/golem.
func init() {
	if bi, ok := debug.ReadBuildInfo(); ok {
		fillFromBuildInfo(bi)
	}
}

// fillFromBuildInfo sets each of Version, Commit and Date that still holds its
// default from bi. The main module's version is set by `go install ...@version`
// (and, from Go 1.24, by `go build` in a Git checkout); a checkout build also
// records vcs.revision and vcs.time. Test binaries record neither, so tests see
// the defaults. Values set by ldflags always win.
func fillFromBuildInfo(bi *debug.BuildInfo) {
	if Version == unsetVersion && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		Version = bi.Main.Version
	}
	for _, s := range bi.Settings {
		fillFromVCSSetting(s)
	}
}

// fillFromVCSSetting fills Commit or Date from one VCS build setting, if the
// ldflags left it at its default.
func fillFromVCSSetting(s debug.BuildSetting) {
	switch {
	case s.Key == "vcs.revision" && Commit == unsetCommit && s.Value != "":
		Commit = s.Value
	case s.Key == "vcs.time" && Date == unsetDate && len(s.Value) >= len("2006-01-02"):
		// RFC 3339 in UTC, e.g. 2026-10-22T22:54:31Z.
		Date = s.Value[:len("2006-01-02")]
	}
}

// ShortCommit returns up to 12 characters of Commit for compact display.
func ShortCommit() string {
	if len(Commit) >= 12 {
		return Commit[:12]
	}
	return Commit
}

// Full returns a human-readable version string for display in --version output.
func Full() string {
	return fmt.Sprintf("%s (%s, %s)", Version, ShortCommit(), Date)
}
