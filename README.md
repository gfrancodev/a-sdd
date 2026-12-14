<p align="center">
  <img src="docs/assets/logo.png" alt="A-SDD logo" width="160">
</p>

# A-SDD: Autonomous Spec-Driven Development

A-SDD is an agent plugin that governs software engineering work from the request to verified
delivery, in any harness: Claude Code, Codex, GitHub Copilot, Cursor, Grok Build, OpenCode,
OpenClaw and ZeroClaw.

The agent reasons; the runtime decides. Intelligence is probabilistic, so everything that must not
depend on it (governance, gates, state, evidence and the conditions for calling something done)
lives in a deterministic Go binary, `asdd`, that every harness calls the same way.

## What it does

- **Recognizes** the machine, the harness and the project with 562 declared detectors, and asks
  the owner only the governance questions that matter, in small batches.
- **Classifies** each demand by type, complexity and risk, and picks a workflow: a fast path for
  a typo, a specification and a task graph for a feature, milestones for a large change.
- **Specifies** in XML: a master specification with objectives, requirements and acceptance
  criteria, and a task specification written only when the task starts.
- **Executes** task by task, with leases and write scopes, and verifies each one with the
  project's own tools: tests, lint, type checks, builds and secret scans.
- **Proves** every acceptance criterion with evidence bound to the Git tree it was observed on.
  When the files change, the evidence goes stale and has to be gathered again.
- **Delivers** under the Git, pull request and release policies of the project, and cleans up only
  the worktrees and branches it created, when they are merged and clean.

## Install

From a release, on Linux or macOS:

```bash
curl -fsSLo install.sh https://github.com/gfrancodev/a-sdd/releases/latest/download/install.sh
less install.sh            # read it first
bash install.sh --dry-run  # see what it would change
bash install.sh
```

On Windows, `installers/install.ps1` does the same, and `install.bat` starts it from a console
without PowerShell open. From a clone, with Go 1.26:

```bash
installers/install.sh --from-source . --dry-run
```

```powershell
.\installers\install.ps1 -FromSource . -Harness claude-code,codex -DryRun
```

The installer downloads the binary of your platform, checks it against `SHA256SUMS`, finds the
harnesses you have and installs the package of each one after showing what it will write. Every
replaced file is backed up; `installers/uninstall.sh` reads the manifest and restores them.

## Update

Run the installer again: it replaces the binary after checking the download and keeps the old one
as a backup. Then write the installed packages again with the new binary, for each directory that
holds them:

```bash
asdd update --dir ~ --dry-run   # what would change
asdd update --dir ~
```

## Use

Ask your agent for the work as you always do. The central skill `a-sdd` takes over and drives the
runtime. The commands are also yours:

```bash
asdd init                         # recognize the project and create .sdd/
asdd governance questions         # what the agent needs you to decide
asdd demand create --title "Export invoices" --objective "..." --criterion "..."
asdd status                       # where everything is and the next step
asdd trace show                   # every requirement from its objective to its evidence
asdd studio                       # the same, in a local web view
```

## Repository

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

## Documentation

- [Runtime architecture](docs/runtime-architecture.md)
- [Authoring content](docs/authoring.md)
- [MCP server](docs/mcp-server.md)
- [Studio API](docs/studio-api.md)
- [Debugging, network captures and tool routing](docs/debugging.md)
- [Evaluations](docs/evaluations.md)
- [Contributing](CONTRIBUTING.md) and [security policy](SECURITY.md)

## Status

Version 0.1.0, not yet released. Released under the [MIT License](LICENSE).
