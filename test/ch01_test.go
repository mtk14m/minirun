//go:build integration && linux

package test

import (
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	r := runMinirun(t, "version")

	if r.Code != 0 {
		t.Errorf("code = %d, want 0 (stderr: %q)", r.Code, r.Stderr)
	}

	if !strings.HasPrefix(r.Stdout, "minirun ") {
		t.Errorf("stdout = %q, want the prefix %q", r.Stdout, "minirun ")
	}

	if !strings.Contains(r.Stdout, "linux/") {
		t.Errorf("stdout = %q, want it to contain OS %q", r.Stdout, "linux/")
	}
}

func TestUnknownCommandExits2(t *testing.T) {
	r := runMinirun(t, "nope")

	if r.Code != 2 {
		t.Errorf("code = %d, want 2 (stderr: %q)", r.Code, r.Stderr)
	}

	if !strings.HasPrefix(r.Stderr, "usage:") {
		t.Errorf("stderr = %q, want it to contain %q", r.Stderr, "usage:")
	}

}
