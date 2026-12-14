package services

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	// EvaluationPromptPlaceholder is replaced by the prompt of a step in the command of a harness.
	EvaluationPromptPlaceholder = "{prompt}"
	// EvaluationModelPlaceholder is replaced by the name of the model in the command of a harness.
	EvaluationModelPlaceholder  = "{model}"
	evaluationNeedsHarness      = "the scenario hands a prompt to an agent; name a harness to play it"
	evaluationWorkspaceLeftover = "the copy of the fixture could not be removed: "
)

// EvaluationPlayer plays one scenario on a disposable copy of its fixture.
type EvaluationPlayer struct {
	sandbox interfaces.EvaluationSandbox
	judge   policies.EvaluationJudge
}

// NewEvaluationPlayer creates the player.
func NewEvaluationPlayer(sandbox interfaces.EvaluationSandbox) *EvaluationPlayer {
	return &EvaluationPlayer{sandbox: sandbox}
}

// Play runs the steps of a scenario in order and stops at the first one that misses its expectation.
// The harness is the command that receives a prompt; it is empty when no harness was named.
func (p *EvaluationPlayer) Play(ctx context.Context, dataset string, scenario entities.EvalScenario, harness []string) entities.EvalResult {
	result := entities.EvalResult{Dataset: dataset, Scenario: scenario.ID, Principle: scenario.Principle, Status: entities.EvalPassed}
	if scenario.NeedsHarness() && len(harness) == 0 {
		result.Status, result.Reasons = entities.EvalSkipped, []string{evaluationNeedsHarness}
		return result
	}
	workspace, err := p.sandbox.Open(ctx, scenario.Fixture)
	if err != nil {
		result.Status, result.Reasons = entities.EvalFailed, []string{err.Error()}
		return result
	}
	for _, step := range scenario.Steps {
		outcome := p.step(ctx, workspace, step, harness)
		result.Steps++
		if outcome.Passed {
			continue
		}
		result.Status, result.Step, result.Reasons, result.Output = entities.EvalFailed, step.ID, outcome.Reasons, outcome.Output
		break
	}
	if err := workspace.Close(); err != nil {
		result.Reasons = append(result.Reasons, evaluationWorkspaceLeftover+err.Error())
	}
	return result
}

func (p *EvaluationPlayer) step(ctx context.Context, workspace interfaces.EvaluationWorkspace, step entities.EvalStep, harness []string) entities.EvalStepOutcome {
	exitCode, output, err := p.run(ctx, workspace, step, harness)
	if err != nil {
		return entities.EvalStepOutcome{Step: step.ID, ExitCode: exitCode, Reasons: []string{err.Error()}, Output: output}
	}
	return p.judge.Step(step, exitCode, output)
}

func (p *EvaluationPlayer) run(ctx context.Context, workspace interfaces.EvaluationWorkspace, step entities.EvalStep, harness []string) (int, string, error) {
	if step.Prompt == "" {
		return workspace.Run(ctx, step.Command, step.Input)
	}
	command := make([]string, 0, len(harness))
	for _, argument := range harness {
		command = append(command, strings.ReplaceAll(argument, EvaluationPromptPlaceholder, step.Prompt))
	}
	return workspace.Hand(ctx, command)
}
