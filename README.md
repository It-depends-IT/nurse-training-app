# Nurse Training App

## Development setup

Enable the repository's git hooks once per clone:

```sh
git config core.hooksPath .hooks
```

The pre-commit hook checks that every backend Go module is tidy. Each service's
Docker image is built without `go.work`, so each module's `go.mod`/`go.sum`
must list all of its own dependencies. After adding or changing imports, run
`go mod tidy` in the affected module (it ignores `go.work`, so plain `go mod tidy`
is enough).
