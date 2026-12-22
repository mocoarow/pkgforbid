# pkgforbid

[![Test](https://img.shields.io/github/actions/workflow/status/mocoarow/pkgforbid/test.yml?branch=main&event=push&logo=github&label=test)](https://github.com/mocoarow/pkgforbid/actions/workflows/test.yml)
[![Codecov](https://img.shields.io/codecov/c/github/mocoarow/pkgforbid?logo=codecov)](https://codecov.io/gh/mocoarow/pkgforbid)
[![Go Reference](https://pkg.go.dev/badge/github.com/mocoarow/pkgforbid.svg)](https://pkg.go.dev/github.com/mocoarow/pkgforbid)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mocoarow/pkgforbid?logo=go)](go.mod)
[![License](https://img.shields.io/github/license/mocoarow/pkgforbid)](LICENSE)

`pkgforbid` is a Go static analysis tool (linter) that detects forbidden package imports, including both direct imports and transitive dependencies.


## Use cases

### If you want to prohibit dependencies on internal packages

```mermaid
graph TD

domain --> repository
```

### If you want to prohibit dependencies on standard libraries

```mermaid
graph TD

domain --> net/http
```

### If you want to prohibit dependencies on standard libraries via internal packages

This tool can detect **transitive dependencies** - if package A imports package B, and package B imports a forbidden package C, then package A will be flagged as violating the rule.

```mermaid
graph TD

domain --> util --> net/http
```

In this example, `domain` package imports `util` package, which in turn imports `net/http`. If `net/http` is forbidden for the `domain` package, this transitive dependency will be detected and reported.

## Installation

```bash
# Build from source
go build -o pkgforbid cmd/pkgforbid/main.go

# Or install directly
go install github.com/mocoarow/pkgforbid/cmd/pkgforbid@latest
```

## How to run

```bash
# Using built binary
./pkgforbid --config=pkgforbid.yaml ./...

# Or if installed
pkgforbid --config=pkgforbid.yaml ./...
```

### Config file

```yaml
packageConfigs:
  "github.com/foo/bar/domain":
    forbiddenPackages:
      - net/http
      - database/sql
      - gorm.io/gorm
      - github.com/foo/bar/repository
  "github.com/foo/bar/service":
    forbiddenPackages:
      - github.com/foo/bar/repository
requiredPackages:
  - "github.com/foo/bar/*/domain"
debug: false  # Set to true to see detailed debug output
```

- `packageConfigs`: Maps package paths to their forbidden import rules
- `forbiddenPackages`: List of packages that the specified package cannot import (directly or transitively)
- `requiredPackages`: Packages matching these patterns must be listed in `packageConfigs`, otherwise they are reported. A pattern also matches packages under it, and `*` matches one path segment: `github.com/foo/bar/*/domain` matches `github.com/foo/bar/x/domain/user`.
- `debug`: When `true`, shows detailed information about package analysis

## Example Output

When a forbidden import is detected, the tool outputs violations with file locations:

```text
./domain/user.go:5:2: imported forbidden package: net/http
./domain/service.go:8:2: imported forbidden package: github.com/foo/bar/repository
```

With debug enabled, you'll also see detailed analysis information about which packages are being checked and their dependencies.