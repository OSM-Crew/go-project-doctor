# go-project-doctor

`go-project-doctor` is a small command-line diagnostic for differences that
often cause a Go project to pass locally but fail in CI.

## Install and run

```bash
go install github.com/OSM-Crew/go-project-doctor/cmd/go-project-doctor@latest
go-project-doctor .
```

The basic command confirms that Go is available and that the target is a Go
module. Add only the checks your project needs:

```bash
go-project-doctor \
  --expect-cgo=0 \
  --require-env=API_URL,TEST_TOKEN \
  --fixture=testdata/ci-response.json \
  .
```

The command also warns when common local configuration files (such as `.env`
or `config.local.yaml`) exist and are ignored by Git. Those files are a common
source of local-only behavior.

Options:

- `--expect-cgo`: expected `CGO_ENABLED` value (`0` or `1`).
- `--require-env`: comma-separated environment variable names that must be set.
- `--fixture`: required fixture path, repeatable.

Warnings are diagnostic findings; they do not make the command fail. Invalid
arguments or an inaccessible project directory return a non-zero status.
