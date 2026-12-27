# Contributing

Thanks for improving this Go LLM gateway learning project.

## Setup

Use Go 1.20 or newer, then run:

```bash
go test ./tests
go run main.go
```

## Before a pull request

- Open an issue first for a large change, such as JWT validation, Redis rate limiting, or multi provider routing.
- Keep changes focused and explain the behavior change.
- Add or update tests for limiter or proxy behavior.
- Run `gofmt` on changed Go files and `go test ./tests`.
- Never commit a real provider key, gateway token, or `.env` file.
- Do not claim production readiness or performance numbers without a reproducible test or benchmark in the pull request.
