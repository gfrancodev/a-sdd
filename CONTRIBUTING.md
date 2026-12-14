# Contributing

A-SDD has two halves, and a change usually touches only one of them.

- **Content**: skills, the agent, the protocol, gates, hooks, policies, governance, questionnaires, detectors, the glossary and the schemas. Plain XML and Markdown at the repository root. Rules in `docs/authoring.md`.
- **Runtime**: the `asdd` binary under `runtime/`. Go, layered. Rules in `docs/runtime-architecture.md`.

## Before you open a pull request

```bash
make check      # format check, vet, tests with the race detector, plugin validation
make build      # bin/asdd
```

`make validate` alone runs the plugin validator: schemas, references between documents, behavior flows, state machines, glossary coverage and typography. It must report zero blocking issues. A new XML element needs its schema, its glossary entry and, when other documents refer to it, a reference rule in `semantic/references.xml`.

## What a change must carry

- A test that fails without the change, for runtime code.
- For content, the validator passing and, when the change alters what an agent does, an eval scenario under `evals/` that covers it.
- No new vocabulary without a glossary entry. No new command in a skill that the binary does not offer: the test `TestSkillsUseExistingCommands` checks it.
- Commits follow Conventional Commits with a gitmoji, for example `:sparkles: feat(gates): add the safe cleanup gate`.
- Pull requests stay small, around 200 changed lines, and state the evidence: the commands you ran and what they printed.

## Rules that are not negotiable

- A control is never weakened to make something pass. If a gate is wrong, change the gate in the open, with the reason.
- Nothing in the runtime runs through a shell, installs software, or writes outside the project and the machine store without an explicit instruction from the user.
- Secrets never reach a document, a log or an evidence file.

## Reporting a security problem

See `SECURITY.md`. Do not open a public issue for a vulnerability.
