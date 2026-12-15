# Repository layout

A-SDD has two halves: content in XML and Markdown at the root, and the `asdd` runtime in Go under
`runtime/`. [Authoring content](authoring.md) covers the first, [runtime architecture](runtime-architecture.md)
the second.

| Path | What it holds |
|------|---------------|
| `skills/`, `agents/` | The central skill, 81 specialized skills and the orchestrator agent |
| `protocol/`, `gates/`, `hooks/`, `policies/` | Workflows, state machines, gates, lifecycle events and policies |
| `governance/`, `questionnaires/`, `discovery/` | Policies with defaults and profiles, the questions behind them, the detectors |
| `schemas/`, `semantic/`, `glossary/`, `registries/` | XSD, Schematron assertions, queries, the meaning of every element, the registries |
| `runtime/` | The `asdd` binary: command line, MCP server and Studio server |
| `adapters/`, `installers/` | One adapter per harness, and the install scripts |
| `studio/` | The A-SDD Studio, plain HTML, CSS and JavaScript |
| `evals/` | Behavior scenarios with fixtures, and their baseline |
| `docs/` | Architecture, authoring, the MCP server, the Studio API, debugging and evaluations |

## Updating an installation

Run the installer again: it replaces the binary after checking the download and keeps the old one
as a backup. Then write the installed packages again with the new binary, for each directory that
holds them:

```bash
asdd update --dir ~ --dry-run   # what would change
asdd update --dir ~
```

## Installing for the user

A package installed for the user (`--scope user`, the default of the installers) reaches every
session of the harness, in every project. Its hooks stay dormant in a project that did not adopt
A-SDD: one without A-SDD state (`.sdd/`) and without a package installed for the project itself.
There every hook call gets the answer of an allowed call, with no guard, no orientation and
nothing written, while the skills and the MCP server stay available. The first `asdd init`, or a
package installed with `--scope project`, adopts the project and the hooks start to judge it.

## Installing on Windows

`installers/install.ps1` does what `install.sh` does, and `install.bat` starts it from a console
without PowerShell open. From a clone:

```powershell
.\installers\install.ps1 -FromSource . -Harness claude-code,codex -DryRun
```

The installer finds the harnesses you have and installs the package of each one after showing
what it will write. Every replaced file is backed up; `installers/uninstall.sh` and
`installers/uninstall.ps1` read the manifest and restore them.
