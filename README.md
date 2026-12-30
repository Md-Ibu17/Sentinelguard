# SentinelGuard

## Project Layout

```
cmd/server/          Application entry point
internal/collector/  Data/event collection
internal/analyzer/   Analysis of collected data
internal/rules/      Detection rules
internal/alerts/     Alerting and notifications
configs/             Configuration files
docs/                Documentation
tests/               Tests
```

## Getting Started

```bash
go run ./cmd/server
```

The server listens on `:8080`:

```bash
curl http://localhost:8080/health
# {"status":"healthy"}
```

## Running Tests

```bash
go test ./...
```
