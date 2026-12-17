package media

import (
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Process is a long-running command, such as ffmpeg serving a live stream.
type Process interface {
	// Stop kills the process and waits for it to exit.
	Stop()
	// Done is closed when the process has exited.
	Done() <-chan struct{}
}

// Starter starts long-running commands.
type Starter interface {
	Start(name string, args ...string) (Process, error)
}

// ExecStarter starts commands with os/exec, sending their output to the
// server's stdout and stderr. A started process is not tied to any request.
type ExecStarter struct{}

func (ExecStarter) Start(name string, args ...string) (Process, error) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &execProcess{cmd: cmd, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		slog.Info("process exited", "command", name, "pid", cmd.Process.Pid, "error", err)
		close(p.done)
	}()
	return p, nil
}

type execProcess struct {
	cmd  *exec.Cmd
	done chan struct{}
	once sync.Once
}

func (p *execProcess) Done() <-chan struct{} { return p.done }

func (p *execProcess) Stop() {
	p.once.Do(func() {
		if err := p.cmd.Process.Kill(); err != nil {
			slog.Warn("kill process", "pid", p.cmd.Process.Pid, "error", err)
		}
	})
	select {
	case <-p.done:
	case <-time.After(10 * time.Second):
		slog.Error("process did not exit after kill", "pid", p.cmd.Process.Pid)
	}
}
