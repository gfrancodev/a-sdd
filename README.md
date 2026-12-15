<p align="center">
  <img src="docs/assets/logo.png" alt="A-SDD logo" width="132">
</p>

<h1 align="center">Autonomous Spec-Driven Development (A-SDD)</h1>

<p align="center"><strong>Your coding agent says it is done. A-SDD makes it prove it.</strong></p>

<p align="center">
  Every requirement traced to the evidence that proves it, every decision on record and every dollar
  accounted for, inside the coding agent you already use.
</p>

<table>
  <tr>
    <td width="50%"><img src="docs/assets/studio/overview-brain.webp" alt="Overview: the whole project as a navigable 3D brain, one node per Studio view, with the lines of what blocks the active demand lit, progress and spend at the top, and what waits on the owner at the right"><br><sub><b>Overview.</b> The whole project as a navigable brain: what blocks the demand, and what waits on you.</sub></td>
    <td width="50%"><img src="docs/assets/studio/tasks-constellation.webp" alt="Tasks: every task of the demand as a constellation ordered by dependency, colored by state"><br><sub><b>Tasks.</b> Every task in dependency order, with its state and the evidence that moved it.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/assets/studio/network-waterfall.webp" alt="Network: an HTTP Archive capture as a waterfall colored by phase, grouped by domain, with filters and secrets redacted"><br><sub><b>Network.</b> HTTP captures as a waterfall by phase, with the secrets redacted on import.</sub></td>
    <td width="50%"><img src="docs/assets/studio/debugging-session.webp" alt="Debugging: a debug session as a disc of stages with its hypotheses, next to the list of sessions"><br><sub><b>Debugging.</b> One hypothesis at a time, inside a time and a cost budget.</sub></td>
  </tr>
</table>

<p align="center"><sub>A-SDD Studio on a sample project, as served by <code>asdd studio</code>.</sub></p>

## You have seen this

- You asked for five things. The agent delivered four and wrote "done".
- The tests "pass", but nobody ran them after the last edit.
- A fix touched a file the task never mentioned.
- A token ended up in a log, a fixture or a commit.
- A debugging session kept spending while it chased the wrong cause.
- The next morning, nobody can say what was decided, by whom, or why.

None of this is the model being careless. It is the model being asked to be its own judge.

## The idea in one line

**The agent reasons; the runtime decides.**

Everything that must not depend on a probabilistic model (governance, gates, state, evidence and
the conditions for calling something done) lives in `asdd`, a deterministic Go binary that every
harness calls the same way. The agent cannot talk its way past it.

## What changes

| Without A-SDD | With A-SDD |
|---|---|
| "Done" is a sentence the agent writes | "Done" is a gate that checks every acceptance criterion against evidence |
| Evidence is a green run from an hour ago | Evidence is bound to the Git tree it was observed on; when the files change, it goes stale |
| The agent edits whatever looks related | Each task has a lease and a write scope; a change outside it fails verification |
| Rules live in a prompt and drift | 193 governance policies in 22 domains, with defaults, profiles and your answers |
| You find the leaked secret in review | Secret scans run in every verification, and network captures are stored redacted |
| Debugging goes on until someone notices | A repeated failure opens a debug session that stops at a time and a cost budget |
| You scroll the chat to know where things are | One status line, a trace from objective to evidence, and a local Studio |

## How it feels to use

1. **Ask as you always do.** "Add CSV export to invoices." The central skill takes it, classifies
   the work by type, size and risk, and picks the path: a fast path for a typo, a specification and
   a task graph for a feature, milestones for a large change.
2. **The runtime holds the line.** Tasks run inside their scope and are verified with your project's
   own tools: tests, lint, type checks, build and secret scan. Every result becomes evidence.
3. **You decide only what is yours.** When a choice needs a person (a policy, a trade-off, a risky
   step) it waits for you, in small batches, with the reason attached. Everything else moves on.

## Built so you can trust it

- **A deterministic core.** State, gates and evidence are computed by code, not by a prompt. The
  same project gives the same verdict in every harness.
- **Proof, not claims.** Each acceptance criterion traces to the evidence that proved it.
  `asdd trace show` prints the chain from objective to evidence.
- **Local and private.** It runs on your machine, with no account and no telemetry. The Studio
  listens on 127.0.0.1 only, and it reads; it never changes anything.
- **Reversible.** The installer shows what it will write before writing it and backs up every file
  it replaces; the uninstaller restores them.
- **Open.** MIT licensed, with the behavior evaluations that keep it honest in this repository.

## It learns your project before it asks you anything

On the first run, 572 detectors read the machine, the harness and the project: languages, package
managers, test runners, CI, Git conventions, debugging tools. Only the questions those detectors
cannot answer reach you.

## When something breaks

When the same task fails its verification a second time and the cause is not known, the runtime
opens a debug session by itself. One hypothesis is tested at a time, and the session stops at 120
minutes or 5 US dollars by default, both adjustable. Network failures can be captured as HTTP
Archives, imported with their secrets redacted, compared and replayed. See
[debugging](docs/debugging.md).

## See it

`asdd studio` opens A-SDD Studio in your browser: what waits on you first, then demands, tasks,
decisions, evidence, gates, costs, debug sessions and network captures, updated live while the
agents work. `asdd studio export` writes the same as one HTML file you can send to someone who does
not run the tool.

## Start in two minutes

A-SDD is not released yet, so for now it installs from a clone, with Go 1.26:

```bash
git clone https://github.com/gfrancodev/a-sdd && cd a-sdd
installers/install.sh --from-source . --dry-run   # see what it would change
installers/install.sh --from-source .
```

The installer finds the harnesses on your machine and installs the package of each one. Then, in
any project:

```bash
asdd init                     # recognize the project and create .sdd/
asdd governance questions     # the few things only you can decide
asdd status                   # where everything is, and the next step
asdd studio                   # the same, in your browser
```

From then on, ask your agent for work as you always do.

## Works where you already work

| Harness | Level | What A-SDD installs | Verified |
|---|---|---|---|
| Claude Code | L5, full enforcement | Central skill, agent, lifecycle hooks, MCP server | Validated locally, 2.1.346 |
| GitHub Copilot | L5, full enforcement | Central skill, agent, lifecycle hooks, MCP server | From its documentation |
| Cursor | L5, full enforcement | Central skill, agent, lifecycle hooks, MCP server | Validated locally, 2.0.13 |
| Google Antigravity | L5, full enforcement | Central skill, agent, lifecycle hooks, MCP server | Validated locally, 1.5.18 |
| Codex | L4, autonomous | Central skill, agent, lifecycle hooks, MCP server | From its documentation |
| Grok Build | L4, autonomous | Central skill, agent, lifecycle hooks, MCP server | Validated locally, 2.0.13 |
| OpenCode | L3, native integration | Central skill, agent, lifecycle hooks, MCP server | Validated locally, 2.4.3 |
| OpenClaw | L3, native integration | Central skill, agent, lifecycle hooks, MCP server | From its documentation |
| ZeroClaw | L2, runtime | Central skill, agent, MCP server | From its documentation |

Levels follow the adapter contract: L2 is the runtime (command line, governance, specifications
and gates), L3 adds native integration (central agent, activation and native events), L4 adds
autonomy (delegation, isolation, recovery and delivery) and L5 full enforcement (permissions,
external control, evidence and audit). At every level the runtime decides what is done. Each
adapter in [`adapters/`](adapters) declares what it enforces and what it cannot.

## In the repository today

82 skills, 193 governance policies, 572 detectors, 29 gates, 30 MCP tools, 28 Studio views and 9
harness adapters.

## Learn more

- [Debugging, network captures and tool routing](docs/debugging.md)
- [Studio API](docs/studio-api.md) and [MCP server](docs/mcp-server.md)
- [Runtime architecture](docs/runtime-architecture.md) and [repository layout](docs/repository.md)
- [Authoring content](docs/authoring.md) and [evaluations](docs/evaluations.md)
- [Contributing](CONTRIBUTING.md) and [security policy](SECURITY.md)

## Status

Version 0.1.0, not yet released. Released under the [MIT License](LICENSE).

Stop taking the agent's word for it. Read the evidence.
