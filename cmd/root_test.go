package cmd

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const usageHeading = "Usage:"

// runCLI runs orchcli in its own process, in an empty directory with no saved
// project, and returns what it printed and its exit code.
func runCLI(t *testing.T, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	testExecutable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	command := exec.CommandContext(t.Context(), testExecutable, args...)
	command.Dir = t.TempDir()
	command.Env = append(os.Environ(), cliProcessEnv+"=1", "HOME="+home, "USERPROFILE="+home,
		"KUBEORCH_CORE_URL=", "KUBEORCH_API_TOKEN=", "KUBEORCH_API_TOKEN_FILE=")
	var out, errOut bytes.Buffer
	command.Stdout, command.Stderr = &out, &errOut
	var exitErr *exec.ExitError
	if err := command.Run(); err != nil && !errors.As(err, &exitErr) {
		t.Fatal(err)
	}
	return out.String(), errOut.String(), command.ProcessState.ExitCode()
}

func TestFailedCommandPrintsItsErrorOnce(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		args      []string
		wantUsage bool
	}{
		{name: "fails while running", args: []string{"status"}, message: "failed to resolve KubeOrch project"},
		{name: "fails while running with silenced errors", args: []string{"mcp"}, message: "configure KUBEORCH_CORE_URL"},
		{name: "unknown command", args: []string{"nope"}, message: `unknown command "nope"`},
		{name: "unknown flag", args: []string{"status", "--nope"}, message: "unknown flag: --nope", wantUsage: true},
		{name: "missing argument", args: []string{"exec"}, message: "requires at least 1 arg(s)", wantUsage: true},
		{name: "missing required flag", args: []string{"ops", "probe", "validate"}, message: `required flag(s) "plan" not set`, wantUsage: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, exitCode := runCLI(t, test.args...)
			if exitCode != 1 {
				t.Errorf("exit code = %d, want 1", exitCode)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want it empty", stdout)
			}
			if count := strings.Count(stderr, test.message); count != 1 {
				t.Errorf("error printed %d times, want once:\n%s", count, stderr)
			}
			if gotUsage := strings.Contains(stderr, usageHeading); gotUsage != test.wantUsage {
				t.Errorf("usage printed = %t, want %t:\n%s", gotUsage, test.wantUsage, stderr)
			}
		})
	}
}
