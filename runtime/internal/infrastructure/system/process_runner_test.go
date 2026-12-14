package system_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/system"
)

const (
	outputLimit     = 4 << 20
	timeoutExitCode = 124
	missingExitCode = 127
)

func run(t *testing.T, request interfaces.ProcessRequest) interfaces.ProcessResult {
	t.Helper()
	result, err := system.NewProcessRunner().Run(context.Background(), request)
	if err != nil {
		t.Fatalf("run %v: %v", request.Command, err)
	}
	return result
}

func TestProcessRunnerCapturesOutputAndExitCode(t *testing.T) {
	passed := run(t, interfaces.ProcessRequest{Command: []string{"sh", "-c", "echo out; echo err 1>&2"}})
	if passed.ExitCode != 0 || !passed.Started || passed.TimedOut {
		t.Fatalf("a command that succeeds: %+v", passed)
	}
	if output := string(passed.Output); !strings.Contains(output, "out") || !strings.Contains(output, "err") {
		t.Fatalf("both streams are captured, got %q", output)
	}
	failed := run(t, interfaces.ProcessRequest{Command: []string{"sh", "-c", "exit 7"}})
	if failed.ExitCode != 7 || !failed.Started {
		t.Fatalf("the exit code of the command is reported, got %+v", failed)
	}
}

func TestProcessRunnerDirectoryInputAndEnvironment(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "marker.txt"), []byte("here"), 0o600); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	listed := run(t, interfaces.ProcessRequest{Command: []string{"ls"}, Directory: directory})
	if !strings.Contains(string(listed.Output), "marker.txt") {
		t.Fatalf("the command runs in the requested directory, got %q", listed.Output)
	}
	echoed := run(t, interfaces.ProcessRequest{Command: []string{"cat"}, Input: []byte("from standard input")})
	if string(echoed.Output) != "from standard input" {
		t.Fatalf("the input reaches the command, got %q", echoed.Output)
	}
	extended := run(t, interfaces.ProcessRequest{Command: []string{"sh", "-c", "echo $FIXTURE_VALUE"}, Environment: []string{"FIXTURE_VALUE=given"}})
	if strings.TrimSpace(string(extended.Output)) != "given" {
		t.Fatalf("the requested environment reaches the command, got %q", extended.Output)
	}
}

// The runner starts an argument vector. Nothing in an argument is interpreted by a shell.
func TestProcessRunnerDoesNotInterpretArguments(t *testing.T) {
	directory := t.TempDir()
	hostile := []string{"$HOME", "`id`", "$(touch injected)", "; touch injected", "| touch injected", "> injected", "*", "a b", ""}
	result := run(t, interfaces.ProcessRequest{Command: append([]string{"printf", "%s\\n"}, hostile...), Directory: directory})
	if string(result.Output) != strings.Join(hostile, "\n")+"\n" {
		t.Fatalf("every argument must arrive as written, got %q", result.Output)
	}
	if _, err := os.Stat(filepath.Join(directory, "injected")); err == nil {
		t.Fatal("an argument was executed by a shell")
	}
	combined, err := system.NewProcessRunner().Run(context.Background(), interfaces.ProcessRequest{Command: []string{"echo hello"}, Directory: directory})
	if combined.Started || !domainerrors.Is(err, domainerrors.ProcessFailed) {
		t.Fatalf("a command line in one argument is not split into a command and arguments: %+v %v", combined, err)
	}
}

func TestProcessRunnerStartFailures(t *testing.T) {
	runner := system.NewProcessRunner()
	result, err := runner.Run(context.Background(), interfaces.ProcessRequest{})
	if !domainerrors.Is(err, domainerrors.ProcessFailed) || result.ExitCode != missingExitCode || result.Started {
		t.Fatalf("an empty command fails to start: %+v %v", result, err)
	}
	result, err = runner.Run(context.Background(), interfaces.ProcessRequest{Command: []string{"asdd-no-such-executable-anywhere"}})
	if !domainerrors.Is(err, domainerrors.ProcessFailed) || result.ExitCode != missingExitCode || result.Started {
		t.Fatalf("a missing executable fails to start: %+v %v", result, err)
	}
	result, err = runner.Run(context.Background(), interfaces.ProcessRequest{Command: []string{"true"}, Directory: filepath.Join(t.TempDir(), "missing")})
	if !domainerrors.Is(err, domainerrors.ProcessFailed) || result.Started {
		t.Fatalf("a missing directory fails to start: %+v %v", result, err)
	}
	if runner.Available("asdd-no-such-executable-anywhere") || !runner.Available("sh") {
		t.Fatal("Available reflects the search path")
	}
}

func TestProcessRunnerTimeout(t *testing.T) {
	started := time.Now()
	result := run(t, interfaces.ProcessRequest{Command: []string{"sleep", "30"}, Timeout: 300 * time.Millisecond})
	if !result.TimedOut || result.ExitCode != timeoutExitCode || !result.Started {
		t.Fatalf("a command that outlives its timeout: %+v", result)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("the timeout must bound the run, it took %s", elapsed)
	}
}

// A command that leaves a child behind must not hold the runtime past the timeout: test
// runners and build tools start children all the time.
func TestProcessRunnerTimeoutWithChildProcess(t *testing.T) {
	started := time.Now()
	result := run(t, interfaces.ProcessRequest{Command: []string{"sh", "-c", "sleep 20 & wait"}, Timeout: 300 * time.Millisecond})
	elapsed := time.Since(started)
	if elapsed > 8*time.Second {
		t.Fatalf("the timeout must bound the run even when a child keeps the output open, it took %s", elapsed)
	}
	if !result.TimedOut || result.ExitCode != timeoutExitCode {
		t.Fatalf("the run is reported as timed out, got %+v", result)
	}
}

// A command that ends but leaves a background process holding its output must not hang the runtime.
func TestProcessRunnerBackgroundProcessKeepsOutputOpen(t *testing.T) {
	started := time.Now()
	result := run(t, interfaces.ProcessRequest{Command: []string{"sh", "-c", "sleep 20 & echo started"}, Timeout: 30 * time.Second})
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Fatalf("the run must end when the command ends, it took %s", elapsed)
	}
	if !strings.Contains(string(result.Output), "started") {
		t.Fatalf("the output written before the end is kept, got %q", result.Output)
	}
}

func TestProcessRunnerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	started := time.Now()
	result, err := system.NewProcessRunner().Run(ctx, interfaces.ProcessRequest{Command: []string{"sleep", "30"}})
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("cancelling the context must stop the command, it took %s", elapsed)
	}
	if err != nil || result.ExitCode == 0 || result.TimedOut {
		t.Fatalf("a cancelled command is a failed command, not a timeout: %+v %v", result, err)
	}
}

func TestProcessRunnerBoundsTheOutput(t *testing.T) {
	result := run(t, interfaces.ProcessRequest{Command: []string{"head", "-c", "6000000", "/dev/zero"}})
	if result.ExitCode != 0 {
		t.Fatalf("the command itself succeeds, got %+v", result.ExitCode)
	}
	if len(result.Output) < outputLimit || len(result.Output) > outputLimit+256 {
		t.Fatalf("the output is cut at the limit plus a notice, got %d bytes", len(result.Output))
	}
	if !bytes.Contains(result.Output[outputLimit:], []byte("truncated")) {
		t.Fatalf("a cut output says so, got %q", result.Output[outputLimit:])
	}
	small := run(t, interfaces.ProcessRequest{Command: []string{"head", "-c", "1000", "/dev/zero"}})
	if len(small.Output) != 1000 {
		t.Fatalf("an output under the limit is kept whole, got %d bytes", len(small.Output))
	}
}

func TestProcessRunnerScrubsTheEnvironment(t *testing.T) {
	secrets := []string{"GITHUB_TOKEN", "MY_SERVICE_SECRET", "DB_PASSWORD", "PGPASSWD", "STRIPE_API_KEY", "LEGACY_APIKEY", "SIGNING_PRIVATE_KEY", "GOOGLE_APPLICATION_CREDENTIALS", "lower_case_token"}
	for _, name := range secrets {
		t.Setenv(name, "leak-"+name)
	}
	t.Setenv("FIXTURE_PLAIN_VALUE", "kept")
	result := run(t, interfaces.ProcessRequest{Command: []string{"env"}})
	output := string(result.Output)
	for _, name := range secrets {
		if strings.Contains(output, "leak-"+name) {
			t.Errorf("the variable %s reached the command", name)
		}
	}
	if !strings.Contains(output, "FIXTURE_PLAIN_VALUE=kept") || !strings.Contains(output, "PATH=") {
		t.Fatalf("ordinary variables are passed on, got %q", output)
	}
	explicit := run(t, interfaces.ProcessRequest{Command: []string{"sh", "-c", "echo $DEPLOY_TOKEN"}, Environment: []string{"DEPLOY_TOKEN=asked-for"}})
	if strings.TrimSpace(string(explicit.Output)) != "asked-for" {
		t.Fatalf("a variable the caller asks for is passed, got %q", explicit.Output)
	}
}

func TestSystemClockIsUniversalTime(t *testing.T) {
	now := system.SystemClock{}.Now()
	if now.Location() != time.UTC || time.Since(now) > time.Minute || time.Since(now) < -time.Minute {
		t.Fatalf("the clock tells the current time in UTC, got %s", now)
	}
}
