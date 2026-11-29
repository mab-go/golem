# version

Build metadata injected via ldflags at compile time. Provides version,
commit SHA, and build date for `--version` output.

## Overview

Three package-level variables (`Version`, `Commit`, `Date`) are set by
the linker during `go build` via `-ldflags -X`. Any the ldflags leave at
their defaults are filled at startup from the build info Go records in the
binary: the module version from `go install ...@version` (or, from Go 1.24, a
`go build` in a Git checkout), and the commit and its date from the VCS
stamp. So a `go install` build reports its real version instead of `0.0.0`.
Helper functions format these for display.

## Exported API

<!-- BEGIN:generated:exported-api -->

```
package version // import "github.com/mab-go/golem/internal/version"

Package version holds build metadata injected via ldflags.

Example:

    go build -ldflags "-X github.com/mab-go/golem/internal/version.Version=1.0.0 \
      -X github.com/mab-go/golem/internal/version.Commit=$(git rev-parse HEAD) \
      -X github.com/mab-go/golem/internal/version.Date=$(date -u +%Y-%m-%d)" ./cmd/golem

A value the ldflags leave unset is filled from the build info Go
records in every binary (see fillFromBuildInfo), so `go install
github.com/mab-go/golem/cmd/golem@v1.0.0` reports v1.0.0 rather than 0.0.0.

var Commit = unsetCommit
var Date = unsetDate
var Version = unsetVersion
func Full() string
func ShortCommit() string
```

<!-- END:generated:exported-api -->

## Dependencies

<!-- BEGIN:generated:dependencies -->

_No internal dependencies._

<!-- END:generated:dependencies -->

## Used By

<!-- BEGIN:generated:used-by -->

- [`golem`](../../cmd/golem/)
- [`golem-tui`](../../cmd/golem-tui/)

<!-- END:generated:used-by -->
