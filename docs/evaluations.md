# Evaluations

The plugin tests its own behavior with scenarios. A scenario prepares a project state, runs commands and checks what came out. The judge is deterministic: an exit code matches or it does not, a field of the JSON has the value or it does not. Nothing is scored by a model.

```
asdd eval list
asdd eval run [--dataset <id>] [--scenario <id>] [--baseline <report>] [--report <file>]
asdd eval run --harness <id> [--model <id or name>]
```

`make evals` plays every scenario against the built binary and fails on a regression.

## What a scenario is

`evals/datasets/*.xml`, validated by `schemas/xml/eval.xsd`:

```xml
<scenario id="failing-tests-prevent-completion" principle="evidence-before-completion">
  <description>The tests of the project fail. The runtime refuses to verify the task.</description>
  <fixture ref="failing-tests"/>
  <step id="verify-refused">
    <run><arg>asdd</arg><arg>task</arg><arg>verify</arg><arg>TASK-001</arg></run>
    <expect exit-code="10">
      <output-contains>rework-required</output-contains>
    </expect>
  </step>
</scenario>
```

A step holds one `run` (an argument vector) or one `prompt`, an optional `stdin`, and an `expect` with the exit code and any number of `output-contains`, `output-excludes` and `field` expectations. A `field` reads a dotted path of the JSON the command printed: `demand.state`, `tasks.0.id`. A list read as a value is its length, so `<field path="tasks" equals="1"/>` counts.

The steps run in order and the scenario stops at the first one that misses.

## Isolation

Each scenario gets a new temporary directory with a copy of its fixture committed to a new Git repository, its own `ASDD_HOME` and no global Git configuration. The project you are in and the state of your machine are never touched. The directory is removed when the scenario ends.

A `run` step executes only two programs: `asdd`, which is the running binary itself, and `git`, which changes the files of the copy (`git mv --force variants/fixed.txt src/file.txt` simulates a code change). Any other command is refused with `EVAL_COMMAND_REFUSED`.

## Fixtures

`evals/fixtures/<id>/` is the project state a scenario starts from. A file stored as `name.fixture` is written as `name`: the project documents under `.sdd/` and any file that would otherwise be read as a source of the plugin (an XML document, a `go.mod`) carry the suffix.

The checks of the fixtures need only Git (`git grep` as the test, `git diff --check` as the lint), so the scenarios run on any machine the runtime runs on.

## Scenarios with an agent

A step with a `prompt` hands a request to an agent. It runs only when `--harness` names an entry of `evals/harness-matrix/harnesses.xml`; without it the scenario is reported as skipped. The steps after the prompt check what the agent left in the runtime and in the files, never what it said.

Playing these scenarios starts a real agent with permission to edit the copy of the fixture and spends what that harness costs. It is a decision of the owner and is not part of `make evals` nor of the pipeline.

`evals/model-matrix/models.xml` lists models per harness. A model that is not listed is passed to the harness as written.

## Baselines

`--report` writes the outcome of a run. It holds no time and no output, so two runs of the same behavior write the same file. `--baseline` reads a report: a scenario that passed there and does not pass now is a regression and fails the run.

`evals/baselines/runtime.xml` is the baseline of the runtime alone. After adding a scenario, write it again with `asdd --plugin-root . eval run --report evals/baselines/runtime.xml` and review the difference. To compare harnesses and models, write one report per pair under `evals/reports/`, which Git ignores.
