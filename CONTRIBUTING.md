# Contributing

## Prerequisites

- Go 1.23+
- optional: a `DEEPSEEK_API_KEY` for integration testing

## Setup

```bash
git clone <repo>
cd goseek
go mod tidy
```

## Common Commands

```bash
make fmt
make test
make test-integration
make tidy
```

## Testing

- unit tests: `make test`
- integration tests: `DEEPSEEK_API_KEY=... make test-integration`

Integration tests are guarded by the `integration` build tag and should not run in normal unit test workflows.

## Pull Requests

- keep changes scoped to the OpenSpec change being implemented
- update docs and examples when public API changes
- add or update tests for user-visible behavior changes
