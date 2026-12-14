# Instructions for agents working on this repository

This repository is the A-SDD plugin itself. Read `CONTRIBUTING.md` first; these are the points an
agent gets wrong most often.

## Two halves

- Content (XML and Markdown at the root) follows `docs/authoring.md`. A new element needs its
  schema in `schemas/xml/`, its entry in `glossary/` and, when other documents refer to it, a rule
  in `semantic/references.xml`.
- The runtime (`runtime/`, Go) follows `docs/runtime-architecture.md`: domain, application,
  infrastructure and presentation; one method per step in `Execute`; no `else`, no `switch`, no
  `any`; errors only through the identifiers of `runtime/internal/domain/errors`; output only
  through named mappers.

## Commands

```bash
make check                        # format, vet, tests with -race, plugin validation, evals
go test ./runtime/...             # tests only
bin/asdd --plugin-root . validate # the plugin validator, after make build
```

Every change must leave `make check` green. Do not run `go mod tidy` unless dependencies changed.

## Rules

- Never run the runtime against this repository as a project. Use a fixture under a temporary
  directory and point `ASDD_HOME` to a temporary directory too.
- A skill may only mention commands the binary has: `TestSkillsUseExistingCommands` checks it.
- A tool of `registries/tools.xml` may only run a command that exists, and a value may never be
  placed where it could become a flag: `TestToolsRunExistingCommands` and the tool checks enforce
  it. After a command changes, generate `registries/commands.xml` again with
  `ASDD_UPDATE_REGISTRY=1 go test ./runtime/internal/presentation/cli -run TestCommandRegistryIsCurrent`.
- Do not weaken a gate, a guard or a test to make something pass. If a control is wrong, change it
  in the open and say why.
- No em dash, en dash or ellipsis character anywhere; the validator rejects them in XML.
