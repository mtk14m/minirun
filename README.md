# minirun

**minirun** is a small container engine written in Go and inspired by Docker.
The project aims to explore Linux process-isolation mechanisms through a simple
implementation built step by step.

## Project status

The project is at the initial chapter: the command-line interface is available and
prints version information. Container creation and execution are not implemented yet.

## Prerequisites

- Go **1.27.3**, the version declared in `go.mod`.
- Linux for future container features based on namespaces, `pivot_root`, cgroups,
  and other Linux kernel mechanisms.
  On macOS or Windows, use a Linux virtual machine for the kernel-related parts.

## Build and run

From the repository root:

```sh
go build -o bin/minirun ./cmd/minirun
go run ./cmd/minirun
```

Run a subcommand with the `version` argument:

```sh
./bin/minirun version
```

The output contains the program version, Go runtime version, and platform, for
example:

```text
minirun dev (go1.27.3, darwin/arm64)
```

Without arguments or with an unknown subcommand, `minirun` prints usage information
to stderr and exits with status code `2`.

## Tests

Run the unit tests from the repository root:

```sh
go test ./...
```

The tests cover the version-line format, exit codes, and arguments accepted by
`realMain`.

## Repository structure

```text
.
├── cmd/minirun/
│   ├── main.go       # Entry point and subcommands
│   └── main_test.go  # CLI unit tests
├── docs/             # Educational course material
├── go.mod            # Go module declaration
└── README.md         # Project overview
```

## Planned features

- Run processes in Linux namespaces.
- Isolate the container filesystem.
- Limit resources with cgroups.
- Add `run` and `inspect` commands.

These items describe the next steps and are not available yet.
