# minirun

minirun is a small container engine written in Go and inspired by Docker.
It is an educational project for exploring Linux process isolation, built
step by step.

## Project status

Phase 1 is complete: minirun has a testable command-line interface, version
information, a Makefile, unit tests, and Linux acceptance tests that launch
the compiled binary.

Container creation and execution are not implemented yet.

## Prerequisites

- Go compatible with the version declared in `go.mod` (`1.27.3`).
- Make and Git for the development commands below.
- Linux for acceptance tests and future container features. On macOS or
  Windows, use a Linux virtual machine for these parts.

The current CLI and unit tests can also run on macOS. Acceptance tests for
this phase require neither root privileges nor a container root filesystem.

## Build and usage

From the repository root:

```sh
make build
./bin/minirun version
```

The build disables Cgo and injects a version derived from
`git describe --tags --always --dirty`, falling back to `dev` if Git fails.
Example output (commit, Go version, and platform will vary):

```text
minirun 4a2a4d8-dirty (go1.27.4, linux/arm64)
```

To override the version for a build:

```sh
make build VERSION=v0.1
```

To run directly with Go, using the default version `dev`:

```sh
go run ./cmd/minirun version
```

Without arguments or with an unknown command, minirun prints usage information
to stderr and exits with code `2`:

```sh
./bin/minirun unknown
echo $?  # 2
```

A successful `version` command returns `0`. If writing its output fails,
minirun reports the error to stderr and returns `1`.

## Development and tests

```sh
make test   # Run unit tests
make lint   # Check formatting and run go vet
make clean  # Remove the generated bin/ directory
```

Unit tests cover version formatting, exit-code translation, command dispatch,
and output-write failures.

On Linux, build the binary before running the acceptance tests:

```sh
make build
go test -tags integration ./test/... -v -count=1
```

These tests launch `bin/minirun` and verify the version output and the behavior
of an unknown command. The `integration && linux` build constraint keeps them
out of ordinary unit-test runs. `-count=1` disables test-result caching so the
binary is executed again.

## Repository structure

```text
.
├── cmd/minirun/
│   ├── main.go           # Entry point, command dispatch, and exit handling
│   └── main_test.go      # CLI unit tests
├── test/
│   ├── harness_test.go   # Acceptance-test helpers
│   └── ch01_test.go      # Phase 1 acceptance tests
├── Makefile              # Build, test, lint, and clean commands
├── go.mod                # Go module declaration
└── README.md
```

## Next steps

- Inspect process namespaces and other Linux process information.
- Run processes in isolated Linux namespaces.
- Provide a dedicated container root filesystem.
- Limit resources with cgroups v2.
- Add layered storage, lifecycle management, networking, and security controls.
- Support OCI images, interactive terminals, metrics, and volumes.

These are planned features, not currently available commands.
