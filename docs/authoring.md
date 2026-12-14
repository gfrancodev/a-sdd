# Authoring the semantic base

Rules for every instruction document of the plugin (skills, agents, protocol, governance,
questionnaires, detectors, policies, glossary). The validator enforces most of them.

## Validate

```bash
asdd --plugin-root . validate            # the whole plugin
asdd --plugin-root . spec validate FILE  # one document
```

A change is acceptable only when the validator reports no issue for the files it touches.

## Language and typography

- English. Short declarative sentences. Imperative for instructions.
- Never use the em dash, the en dash or the ellipsis character. The validator rejects them.
- No filler, no marketing words, no repetition of what another document already defines.
- One meaning per element. If a word needs explaining, it belongs in the glossary.

## Structure

- The vocabulary has no namespace. A document may only use elements its schema declares
  (`schemas/xml/`, mapped by root element in `schemas/catalog.xml`). Read the schema first.
- Identifiers are lower case words joined by `-` or `.` (`task.verify`, `quality.lint.enabled`).
  Record identifiers are upper case (`GOV-QA-001`, `TASK-003`).
- Cross references must resolve. `semantic/references.xml` lists every rule: a gate, event, skill,
  capability, condition, policy, workflow or question that is referenced must be declared.
- Do not edit a shared registry to make your reference resolve unless that registry is in your
  scope. Use what is declared, or report what is missing.
- Regular expressions use RE2 syntax (the Go `regexp` package): no lookahead, no backreferences.
- Commands are argument vectors (`<command><arg>go</arg><arg>test</arg></command>`), never a
  shell line.

## Skills

- One directory per skill, one file: `skills/<id>/SKILL.md`. YAML frontmatter with `name`
  (equal to the directory and to the registry id) and `description` (copy it from
  `registries/skills.xml`, inside double quotes), then the XML body with root
  `<skill id="<id>" version="1.0">`. Nothing else in the file.
- The body is the universal contract, in this order, omitting what does not apply: identity,
  purpose, activation, applicability, inputs, preconditions, knowledge, principles, rules,
  prohibitions, routing, procedures, decision-criteria, error-handling, outputs,
  postconditions, verification, completion.
- `principles` restate principles of `protocol/constitution.xml` by id. Do not invent principles.
- A skill says what only this responsibility knows: the decisions, the order, the traps and the
  failure handling. It does not explain the process as a whole and does not restate other skills.
- The runtime decides transitions, gates and completion. A skill tells the agent which `asdd`
  command produces the evidence, never to assert an outcome.
- `skills/verification/SKILL.md` is the reference example.

## Governance

- `governance/defaults/<domain>.xml` is a `policy-catalog`. A policy id starts with the domain id
  (`quality.lint.enabled`). The default is the safest value that does not interrupt work.
- A policy that grants the agent authority over something external or irreversible defaults to
  the restrictive value and is `protected="true"`.
- Profiles only override values. They never define policies.

## Questionnaires

- A question exists only for a decision that discovery cannot make. It names the policy it sets,
  what discovery inspects, when it is skipped, the alternatives with benefit and trade off, and
  a recommendation.
- `questionnaires/onboarding/quality.xml` is the reference example.

## Detectors

- A detector matches facts (`executable`, `file`, `directory`, `glob`, `json-value`, `text-match`,
  `environment-variable`) and yields findings, capabilities and policy values with a confidence.
- Paths are relative to the project root for project scope and to the home directory for machine
  and harness scope.
- `discovery/detectors/testing-tools.xml` is the reference example.
