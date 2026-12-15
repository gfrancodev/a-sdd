# ADR-001: Automatic investigation of failed verifications

- Status: accepted
- Date: 2026-12-14

## Context

A failed verification means a check of the project did not pass. The agent has to reproduce the
failure and find its cause, but opening a debug session by hand is slow and easy to forget, and an
investigation that is not recorded cannot be audited or resumed.

## Decision

`OpenInvestigationUseCase` opens a debug session for a failed task verification according to the
governance policy `debugging.session.required-for`:

- `never`: investigations are not recorded and the runtime opens no session by itself;
- `unknown-cause` (default): the session opens when the same task fails its verification a second
  time;
- `always`: the session opens on every failed verification of the task.

A session that is already open for the same task is reused instead of opening another, and the
instruction printed by `asdd task verify` names it, so the agent continues with
`asdd debug show SESSION`. A new session starts with the `verification-failure` signal, which selects the
`verification` strategy of `protocol/debugging/strategies.xml`.

## Consequences

Failures are investigated while their context is fresh, and every investigation leaves a record.
The session is bounded by the budgets of [ADR-002](002-debug-session-budgets.md).
