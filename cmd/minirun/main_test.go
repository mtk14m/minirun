package main

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func TestVersionLine(t *testing.T) {
	line := versionLine("v1.2.3")

	prefix := "minirun v1.2.3"
	if !strings.HasPrefix(line, prefix) {
		t.Errorf("want line to start with %q, got %q", prefix, line)
	}

	wants := []string{
		runtime.GOOS,
		runtime.GOARCH,
		runtime.Version(),
	}

	for _, want := range wants {
		if !strings.Contains(line, want) {
			t.Errorf("line contains %q but want %q", line, want)
		}
	}

}

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{
			name: "nil error",
			err:  nil,
			want: 0,
		},
		{
			name: "direct exitErrror",
			err:  exitError{7},
			want: 7,
		},
		{
			name: "envelopped exitError",
			err:  fmt.Errorf("envelopped: %w", exitError{3}),
			want: 3,
		},
		{
			name: "other errors",
			err:  errors.New("others"),
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := exitCode(tt.err)
			if got != tt.want {
				t.Errorf("exitCode(%v) = %d, attendu %d", tt.err, got, tt.want)
			}
		})
	}
}

func TestRealMain(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		codeWant       int
		stdoutContains string
		errorContains  string
	}{
		{
			name:           "no args(nil)",
			args:           nil,
			codeWant:       2,
			stdoutContains: "",
			errorContains:  "usage",
		},
		{
			name:           "unkmown sub-command",
			args:           []string{"nope"},
			codeWant:       2,
			stdoutContains: "",
			errorContains:  "usage",
		},
		{
			name:           "command version",
			args:           []string{"version"},
			codeWant:       0,
			stdoutContains: "minirun ",
			errorContains:  "",
		},
	}

	for _, cas := range tests {
		t.Run(cas.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := realMain(cas.args, &out, &errOut)

			if code != cas.codeWant {
				t.Errorf("code = %d, want %d (stderr: %q)", code, cas.codeWant, errOut.String())
			}

			if !strings.Contains(out.String(), cas.stdoutContains) {
				t.Errorf("stdout = %q, should contains %q", out.String(), cas.stdoutContains)
			}

			if !strings.Contains(errOut.String(), cas.errorContains) {
				t.Errorf("errOut = %q, should conatains %q", errOut.String(), cas.errorContains)
			}
		})
	}

}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestRealMainWriteError(t *testing.T) {
	var stderr bytes.Buffer
	code := realMain([]string{"version"}, failingWriter{}, &stderr)

	if code != 1 {
		t.Errorf("code = %d, want 1 (stderr: %q)", code, stderr.String())
	}

	if !strings.Contains(stderr.String(), "minirun: write failed") {
		t.Errorf("stderr = %q, want it to contains %q", stderr.String(), "minirun: write failed")
	}
}
