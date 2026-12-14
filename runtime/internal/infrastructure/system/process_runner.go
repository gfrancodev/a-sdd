// Package system reaches the operating system: processes, clock and Git.
package system

import (
	"bytes"
	"context"
	stderrors "errors"
	"os"
	"os/exec"
	"strings"
	"time"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	defaultProcessTimeout = 10 * time.Minute
	maximumOutputBytes    = 4 << 20
	timeoutExitCode       = 124
	startFailureExitCode  = 127
	truncationNotice      = "\n[output truncated by the runtime]\n"
	// outputGracePeriod is how long the runner waits for the output after the command ended or
	// was stopped. A process the command left behind can hold the output open for as long as it lives.
	outputGracePeriod = 2 * time.Second
)

// sensitiveEnvironmentMarkers name variables that are not passed to the commands the runtime runs.
var sensitiveEnvironmentMarkers = []string{"TOKEN", "SECRET", "PASSWORD", "PASSWD", "API_KEY", "APIKEY", "PRIVATE_KEY", "CREDENTIAL"}

// ProcessRunner runs commands as argument vectors, without a shell.
type ProcessRunner struct{}

// NewProcessRunner creates the runner.
func NewProcessRunner() *ProcessRunner { return &ProcessRunner{} }

// Run executes a command and captures its combined output.
func (r *ProcessRunner) Run(ctx context.Context, request interfaces.ProcessRequest) (interfaces.ProcessResult, error) {
	if len(request.Command) == 0 {
		return interfaces.ProcessResult{ExitCode: startFailureExitCode}, domainerrors.New(domainerrors.ProcessFailed, "the command is empty")
	}
	timeout := request.Timeout
	if timeout <= 0 {
		timeout = defaultProcessTimeout
	}
	bounded, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command := exec.CommandContext(bounded, request.Command[0], request.Command[1:]...)
	command.Dir = request.Directory
	command.Env = append(scrubbedEnvironment(), request.Environment...)
	command.Stdin = bytes.NewReader(request.Input)
	output := &boundedBuffer{limit: maximumOutputBytes}
	command.Stdout = output
	command.Stderr = output
	command.WaitDelay = outputGracePeriod
	started := time.Now()
	err := command.Run()
	if stderrors.Is(err, exec.ErrWaitDelay) {
		// The command ended; only a process it left behind still held the output.
		err = nil
	}
	result := interfaces.ProcessResult{Output: output.Bytes(), Duration: time.Since(started), Started: true}
	if stderrors.Is(bounded.Err(), context.DeadlineExceeded) {
		result.ExitCode = timeoutExitCode
		result.TimedOut = true
		return result, nil
	}
	var exitError *exec.ExitError
	if stderrors.As(err, &exitError) {
		result.ExitCode = exitError.ExitCode()
		return result, nil
	}
	if err != nil {
		result.ExitCode = startFailureExitCode
		result.Started = false
		return result, domainerrors.Wrap(domainerrors.ProcessFailed, err, request.Command[0])
	}
	return result, nil
}

// Available reports whether an executable resolves on the search path.
func (r *ProcessRunner) Available(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func scrubbedEnvironment() []string {
	environment := []string{}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if sensitiveName(name) {
			continue
		}
		environment = append(environment, entry)
	}
	return environment
}

func sensitiveName(name string) bool {
	upper := strings.ToUpper(name)
	for _, marker := range sensitiveEnvironmentMarkers {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	return false
}

type boundedBuffer struct {
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func (b *boundedBuffer) Write(content []byte) (int, error) {
	remaining := b.limit - b.buffer.Len()
	if remaining <= 0 {
		b.truncated = true
		return len(content), nil
	}
	if len(content) > remaining {
		b.truncated = true
		b.buffer.Write(content[:remaining])
		return len(content), nil
	}
	b.buffer.Write(content)
	return len(content), nil
}

func (b *boundedBuffer) Bytes() []byte {
	if !b.truncated {
		return b.buffer.Bytes()
	}
	return append(b.buffer.Bytes(), []byte(truncationNotice)...)
}

// SystemClock tells the time of the machine in UTC.
type SystemClock struct{}

// Now returns the current time.
func (SystemClock) Now() time.Time { return time.Now().UTC() }
