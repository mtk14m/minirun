//go:build integration && linux

package test

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

func TestInspectRunningProcess(t *testing.T) {

	cmd := exec.Command("sleep", "30")
	err := cmd.Start()
	if err != nil {
		t.Fatal(err)
	}

	defer cmd.Wait()
	defer cmd.Process.Kill()

	pid := strconv.Itoa(cmd.Process.Pid)
	r := runMinirun(t, "inspect", pid)

	if r.Code != 0 {
		t.Errorf("code = %d, want 0 (stderr: %q)", r.Code, r.Stderr)
	}

	if !strings.Contains(r.Stdout, "sleep") {
		t.Errorf("stdout = %q, want it to contains 'sleep'", r.Stdout)
	}

	if !strings.Contains(r.Stdout, "namespaces") {
		t.Errorf("stdout = %q, want it to contains 'namespaces'", r.Stdout)
	}

	inspectedNamespaces := getInspectedNamespaces(t, r.Stdout)
	wantedNamespaces := []string{"mnt", "uts", "ipc", "pid", "net", "cgroup", "user"}

	for _, ns := range wantedNamespaces {
		if _, ok := inspectedNamespaces[ns]; !ok {
			t.Errorf("namespace %q non shared with init", ns)
		}
	}
}

func TestInspectMissingProcess(t *testing.T) {

	r := runMinirun(t, "inspect", "99999999")
	if r.Code == 0 {
		t.Errorf("code = %d, want other than 0 (stderr: %q)", r.Code, r.Stderr)
	}

	if !strings.Contains(r.Stderr, "not found") {
		t.Errorf("stderr = %q, want it to contains 'not found'", r.Stderr)
	}
}

func getInspectedNamespaces(t *testing.T, stdout string) map[string]string {
	t.Helper()

	splitStdout := strings.Split(stdout, "\n")

	validKey := make(map[string]string)

	for _, line := range splitStdout {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "mnt", "uts", "ipc", "pid", "net", "cgroup", "user":
			if strings.Contains(line, "= init") {
				validKey[fields[0]] = fields[0]
			}
		}
	}

	return validKey
}
