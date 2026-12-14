package workspace

import (
	"context"
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const topLevelPathspec = ":(top,literal)"

// CommitRequest asks to commit the work of a task, or of a whole demand when no task is named.
type CommitRequest struct {
	Demand     string
	Task       string
	Message    string
	Title      string
	Governance entities.EffectiveGovernance
}

// CommitOutcome is what a commit request produced. A refusal changed nothing.
type CommitOutcome struct {
	Committed bool
	Revision  string
	Branch    string
	Files     []string
	LeftOut   []string
	Refusal   string
	Output    string
}

// Committer commits the files a task was allowed to write, and only those, with a message
// in the convention of the project. The hooks of the repository always run.
type Committer struct {
	reader  interfaces.WorkingCopyReader
	writer  interfaces.WorkingCopyWriter
	tasks   *services.TaskStateService
	locator *Locator
	scopes  policies.TaskRules
	rules   policies.WorkspaceCommitRules
}

// NewCommitter creates the collaborator.
func NewCommitter(reader interfaces.WorkingCopyReader, writer interfaces.WorkingCopyWriter, tasks *services.TaskStateService, locator *Locator) *Committer {
	return &Committer{reader: reader, writer: writer, tasks: tasks, locator: locator}
}

// Commit stages and commits the changed files inside the write scope.
func (c *Committer) Commit(ctx context.Context, request CommitRequest) (CommitOutcome, error) {
	rules := settings{request.Governance}
	if rules.text(PolicyCommitStrategy, "") == CommitStrategyManual {
		return CommitOutcome{Refusal: "governance sets git.commits.strategy to manual: the owner commits"}, nil
	}
	demand, _ := c.locator.Demand(ctx, request.Demand)
	directory := c.locator.Directory(demand)
	status, err := c.reader.Status(ctx, directory)
	if err != nil {
		return CommitOutcome{}, err
	}
	outcome := CommitOutcome{Branch: status.Branch}
	if status.Detached {
		outcome.Refusal = "the working tree is on a detached revision: a commit there belongs to no branch"
		return outcome, nil
	}
	if c.locator.Protected(status.Branch, request.Governance) && !rules.enabled(PolicyProtectedCommit) {
		outcome.Refusal = "the branch " + status.Branch + " is protected and governance does not allow a direct commit: create the branch of the demand with asdd workspace branch create"
		return outcome, nil
	}
	scope, err := c.writeScope(ctx, request)
	if err != nil {
		return outcome, err
	}
	outcome.Files, outcome.LeftOut = c.partition(status, scope)
	if len(outcome.Files) == 0 {
		return outcome, nil
	}
	message := firstText(request.Message, c.composed(request, demand, rules))
	if violations := c.rules.Violations(message, rules.text(PolicyCommitConvention, policies.CommitConventionConventional), rules.enabled(PolicyHarnessCoAuthor)); len(violations) > 0 {
		outcome.Refusal = "the commit message is not acceptable: " + strings.Join(violations, "; ")
		return outcome, nil
	}
	paths := []string{}
	for _, file := range outcome.Files {
		paths = append(paths, topLevelPathspec+file)
	}
	output, revision, err := c.writer.Commit(ctx, interfaces.CommitRequest{Directory: directory, Message: message, Paths: paths, Sign: rules.enabled(PolicySigningRequired)})
	outcome.Output = output
	if err != nil {
		outcome.Refusal = "Git did not create the commit: " + err.Error()
		return outcome, nil
	}
	outcome.Committed, outcome.Revision = true, revision
	return outcome, nil
}

// writeScope returns the patterns the commit may contain: the scope of the task, or the
// scopes of every task of the demand. No pattern at all means the demand has no plan, and
// then every changed file belongs to it.
func (c *Committer) writeScope(ctx context.Context, request CommitRequest) ([]string, error) {
	if request.Demand == "" {
		return []string{}, nil
	}
	graph, _, err := c.tasks.Snapshot(ctx, request.Demand)
	if err != nil {
		return []string{}, nil
	}
	if task, found := graph.Task(request.Task); found {
		return task.WriteScope, nil
	}
	scope := []string{}
	for _, task := range graph.Tasks {
		if len(task.WriteScope) == 0 {
			return []string{}, nil
		}
		scope = append(scope, task.WriteScope...)
	}
	return scope, nil
}

// partition separates the changed files inside the write scope from the ones outside it.
// Paths are relative to the top of the repository; the scope is relative to the project.
func (c *Committer) partition(status entities.WorkingCopyStatus, scope []string) ([]string, []string) {
	inside, outside := []string{}, []string{}
	for _, file := range status.Changed {
		relative, belongs := strings.CutPrefix(file, status.Prefix)
		if belongs && c.scopes.InScope(relative, scope) {
			inside = append(inside, file)
			continue
		}
		outside = append(outside, file)
	}
	return inside, outside
}

// composed writes the message when the caller gave only the title of the task.
func (c *Committer) composed(request CommitRequest, demand entities.Demand, rules settings) string {
	title := firstText(request.Title, demand.Title)
	if title == "" {
		return ""
	}
	reference := strings.TrimSuffix(fmt.Sprintf("%s %s", request.Demand, request.Task), " ")
	return c.rules.Compose(rules.text(PolicyCommitConvention, policies.CommitConventionConventional), demand.Classification.Type, title, reference)
}
