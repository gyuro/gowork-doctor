# gowork-doctor

`gowork-doctor` is a diagnostics/lint CLI for Go workspaces (`go.work`) in monorepos.

It helps explain **why** your workspace is unhealthy and gives structured findings you can use in CI.

## What it checks (MVP)

1. **Workspace use targets**
   - missing directories
   - missing `go.mod` in `use` targets

2. **Module path validity**
   - invalid module paths (using `golang.org/x/mod/module.CheckPath`)

3. **Go version consistency**
   - module `go` directive higher than workspace `go`
   - mixed module `go` versions

4. **Replace rule sanity**
   - conflicting replaces in `go.work`
   - module-level replaces conflicting with workspace replace
   - missing local replace targets

5. **Probe commands**
   - `go list ./...`
   - `go work sync` on a **staged temp copy** (safe probe, avoids modifying real workspace)

## Build

```bash
go build ./cmd/gowork-doctor
```

## Usage

From anywhere inside a workspace:

```bash
./gowork-doctor
```

Flags:

```text
-root <path>     path inside workspace (default: .)
-json            emit machine-readable JSON
-no-probe        skip subprocess probes
-strict          fail on warnings (exit code 1)
-version         print version
```

Examples:

```bash
# Human-readable report
gowork-doctor -root .

# JSON report for CI or bots
gowork-doctor -json > report.json

# Lint-only mode (no subprocess probes)
gowork-doctor -no-probe
```

## Exit codes

- `0`: no error-level findings and probes succeeded
- `1`: at least one error-level finding or probe failure
- with `-strict`: warnings also cause exit code `1`

## Why this tool

Go workspace failures are often surfaced as raw command errors.
`gowork-doctor` adds a deterministic diagnosis layer so teams can quickly identify root causes and fix order.

## Limitations (current)

- Focused on workspace/module configuration diagnostics (not full semantic package graph linting).
- `go work sync` probe runs on a staged copy; if modules live outside workspace root, staging may be partial.

## License

MIT
