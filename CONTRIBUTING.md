# Contributing

## Local setup

```bash
go test ./...
go build ./cmd/gowork-doctor
```

## Quality checks

```bash
make fmt
make test
make build
```

## Notes

- Keep findings deterministic and easy to parse.
- Prefer additive checks with explicit finding codes.
- Update README and CHANGELOG when behavior changes.
