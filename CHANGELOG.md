# Changelog

## [0.1.0] - 2026-02-20

### Added
- Initial `gowork-doctor` CLI (`cmd/gowork-doctor`).
- Workspace diagnostics for:
  - missing `use` targets / missing `go.mod`
  - invalid module paths
  - inconsistent `go` directives
  - replace conflicts and missing local replace paths
- Probe execution:
  - `go list ./...`
  - staged `go work sync` (safe temp-copy execution)
- Human and JSON report outputs.
- Unit tests for core analysis logic.
- CI workflow for build + test.
