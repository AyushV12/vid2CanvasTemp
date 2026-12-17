package media

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os/exec"
	"strings"
)

// Runner runs a command and returns its stdout.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// ExecError is a failed command. Its message is the underlying error alone
// ("exit status 1"), as the legacy code returned, so responses that include
// it do not change. Stderr carries the tool's own explanation.
type ExecError struct {
	Command string
	Stderr  string
	Err     error
}

func (e *ExecError) Error() string { return e.Err.Error() }
func (e *ExecError) Unwrap() error { return e.Err }

// Stderr returns the tool's stderr from err when err came from a Runner.
func Stderr(err error) string {
	var execErr *ExecError
	if errors.As(err, &execErr) {
		return execErr.Stderr
	}
	return ""
}

// ExecRunner runs commands with os/exec and logs failures with stderr.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		execErr := &ExecError{Command: cmd.String(), Stderr: strings.TrimSpace(stderr.String()), Err: err}
		slog.Error("command failed", "command", execErr.Command, "error", err, "stderr", execErr.Stderr)
		return stdout.Bytes(), execErr
	}
	return stdout.Bytes(), nil
}
