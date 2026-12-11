//go:build integration && linux

package test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func binPath(t *testing.T) string {
	t.Helper()

	path, err := filepath.Abs("../bin/minirun")
	if err != nil {
		t.Fatal(err)
	}
	_, err = os.Stat(path)
	if err != nil {
		t.Fatal(err, "binairy no exist, run make build")
	}
	return path
}

func needRoot(t *testing.T) {
	t.Helper()

	euid := os.Geteuid()
	if euid != 0 {
		t.Skip("current user is not root")
	}
}

func needRootfs(t *testing.T) string {
	t.Helper()

	rootfs := os.Getenv("MINIRUN_TEST_ROOTFS")

	if rootfs == "" {
		t.Skip("current env do not have rootfs variable")
	}

	rootfsPath, err := filepath.Abs(rootfs)

	if err != nil {
		t.Fatal(err, "error binding rootfs path")
	}
	return rootfsPath
}

type result struct {
	Stdout string
	Stderr string
	Code   int
}

func runMinirun(t *testing.T, args ...string) result {
	t.Helper()

	cmd := exec.Command(binPath(t), args...)
	var out, errOut bytes.Buffer

	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()

	code := 0
	var exitErr *exec.ExitError

	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatal(err, "an error occured")
	}

	return result{
		Stdout: strings.TrimSpace(out.String()),
		Stderr: strings.TrimSpace(errOut.String()),
		Code:   code,
	}
}
