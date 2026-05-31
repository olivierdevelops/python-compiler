// Package runner is a raw adapter that executes a native binary, streaming
// its standard streams to the caller. It has no knowledge of the system's
// types or protocols — it just runs a file and reports the exit code.
package runner

import (
	"io"
	"os/exec"
)

// Run executes the binary at path, wiring its stdout/stderr to the given
// writers, and returns the process exit code. A non-nil error is returned
// only when the binary could not be started (not when it exits non-zero —
// that is reported through the returned code).
func Run(path string, stdout, stderr io.Writer) (int, error) {
	cmd := exec.Command(path)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), nil
	}
	return 1, err
}
