package interfaces

import (
	"context"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ProcessRequest describes a command to run, as an argument vector.
type ProcessRequest struct {
	Command     []string
	Directory   string
	Environment []string
	Timeout     time.Duration
	Input       []byte
}

// ProcessResult is what a command produced.
type ProcessResult struct {
	ExitCode int
	Output   []byte
	Duration time.Duration
	TimedOut bool
	Started  bool
}

// ProcessRunner runs commands without a shell.
type ProcessRunner interface {
	Run(ctx context.Context, request ProcessRequest) (ProcessResult, error)
	// Available reports whether an executable resolves on the search path.
	Available(name string) bool
}

// RevisionProvider identifies the content of the working tree of a project.
type RevisionProvider interface {
	Current(ctx context.Context) (entities.Revision, error)
	// ChangedFiles lists the files that differ from the given tree identifier.
	ChangedFiles(ctx context.Context, sinceTree string) ([]string, error)
	// Repository reports whether the project is a Git repository.
	Repository(ctx context.Context) bool
}

// Clock tells the time.
type Clock interface {
	Now() time.Time
}

// BuiltinInput is what a builtin provider receives.
type BuiltinInput struct {
	Demand     string
	Task       string
	Event      string
	Revision   entities.Revision
	Governance entities.EffectiveGovernance
	Payload    map[string]string
}

// BuiltinResult is what a builtin provider returns.
type BuiltinResult struct {
	Status  string
	Summary string
	Output  string
}

// Builtin is a capability provider implemented by the runtime.
type Builtin func(ctx context.Context, input BuiltinInput) (BuiltinResult, error)

// ProbeInput is what a workspace probe receives.
type ProbeInput struct {
	Demand     string
	Task       string
	Resource   string
	Revision   entities.Revision
	Governance entities.EffectiveGovernance
}

// Probe answers one question about the workspace for a gate. It returns whether the
// expectation holds and what was observed.
type Probe func(ctx context.Context, input ProbeInput) (bool, string, error)
