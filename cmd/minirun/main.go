package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
)

var version = "dev"

func main() {
	code := realMain(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(code)
}
func versionLine(v string) string {
	return fmt.Sprintf("minirun %s (%s, %s/%s)", v, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func exitCode(err error) int {

	if err == nil {
		return 0
	}

	var target exitError

	if errors.As(err, &target) {
		return target.code
	}
	return 1
}

func usage(w io.Writer) {

	fmt.Fprintln(w, "usage: minirun version")
}

func realMain(args []string, stdout, stderr io.Writer) int {

	if len(args) == 0 {
		usage(stderr)
		return 2
	}

	switch {
	case args[0] == "version":
		vline := versionLine(version)
		_, err := fmt.Fprintln(stdout, vline)
		if err != nil {
			fmt.Fprintf(stderr, "minirun: %v\n", err)
		}
		return exitCode(err)
	default:
		usage(stderr)
		return 2
	}
}
