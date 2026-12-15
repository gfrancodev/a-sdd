# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

The primary user is the owner of a software project, or its tech lead, who has delegated engineering work to coding agents. They open A-SDD Studio on their own machine, often on a second monitor during long agent sessions, to see what is waiting on them (decisions, failing gates, governance questions, budget) and to audit the evidence the work produced. They do not change anything from the Studio; they read, judge and then act through the agent or the `asdd` command line.

## Product Purpose

A-SDD is an agent plugin that governs software engineering work from the request to verified delivery, in any harness (Claude Code, Codex, GitHub Copilot, Cursor, Google Antigravity, Grok Build, OpenCode, OpenClaw and ZeroClaw). Studio is its local, read-only window: it shows the project, its demands, tasks, decisions, evidence, controls, costs, diagnostics and delivery as the runtime recorded them. Success is that the owner knows within seconds what needs them, and can trust what they see because every figure traces back to a runtime record.

## Positioning

The agent reasons; the runtime decides. Everything that must not depend on a probabilistic model (governance, gates, state, evidence and the conditions for calling something done) lives in a deterministic Go binary, `asdd`, that every harness calls the same way. Studio never moves state: it only shows what the runtime recorded, with its evidence.

## Operating Context

- Studio is served by `asdd studio` from the project root, on localhost, and is embedded in the binary.
- It reads the JSON API under `/api/v1` that runs real `asdd` commands; docs/studio-api.md lists the endpoints and views.
- A live event stream updates the screens while agents work.
- The owner can export a static HTML report of a view for people who do not run the Studio.
- Work is organized as demands (a request with its workflow phase), tasks with leases and verification, decisions, evidence identifiers (EV-...), HTTP Archive captures (HAR-...), debug sessions (DEBUG-...), gates, hooks, governance policies, questionnaires, costs, branches and worktrees.

## Capabilities and Constraints

- Local only: no remote service, no account, no telemetry.
- Read-only: no control in the Studio changes runtime state.
- Strict Content Security Policy: scripts and styles from the same origin only; no external fonts, images or scripts; no inline style attributes.
- Plain ES modules, no framework and no bundler; the server bundles the modules it serves.
- Light and dark themes, following the system by default.
- Interface text in English.
- Must keep working against an older runtime that lacks newer endpoints, degrading screen by screen.
- Browser suites (real server, mock and older runtime) gate every interface change, with axe in both themes and no horizontal overflow at 390 and 1440 pixels.
- The repository forbids the em dash, the en dash and the ellipsis character in every file.

## Brand Commitments

- Name: A-SDD, Autonomous Spec-Driven Development; the window is A-SDD Studio.
- Logo: docs/assets/logo.png, a dark rounded square with a champagne gold "A" ribbon and a small star; studio/assets/icons/mark.svg wraps the same cropped logo at 128 px for the Studio mark, the favicon and the exported report.
- License: MIT. Repository: github.com/gfrancodev/a-sdd.

## Evidence on Hand

- A real fixture project with four demands, tasks, decisions, evidence, costs, a network capture and debug sessions, used by the browser suites and the mock (studio/mock/data).
- No customers, testimonials, benchmarks or adoption figures exist; none may be invented.

## Product Principles

1. Trust comes from provenance: every figure on screen traces to a runtime record and its evidence.
2. What waits on the owner comes first; everything else can wait a click.
3. Read, never act: the Studio informs a decision the owner then makes through the agent or the command line.
4. Degrade, never break: a missing endpoint or an older runtime empties one area and says why, the rest keeps working.
5. Calm under long sessions: the window stays legible and unobtrusive on a second monitor for hours.

## Accessibility & Inclusion

WCAG 2.2 AA is required: keyboard operation of every control and visualization, a text equivalent for every chart or canvas, visible focus, reduced motion honored, and contrast met in both themes.
