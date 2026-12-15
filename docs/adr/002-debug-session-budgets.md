# ADR-002: Time and cost budgets for debug sessions

- Status: accepted
- Date: 2026-12-14

## Context

A debug session already had a hypothesis budget, `debugging.hypotheses.max`. Nothing stopped a
session that stayed open for hours, or one that kept spending while it chased the wrong cause.

## Decision

Two governance policies bound every session:

- `debugging.session.max-minutes`, default 120, from 5 to 1440;
- `debugging.session.max-cost-usd`, default 5, from 1 to 1000.

Before each change to a session, the runtime sums the minutes since the session opened and the
usage the demand recorded since then, and `DebugSessionRules.Spend` compares them with the budgets.
When one is exceeded the session is blocked with `DEBUG_BUDGET_EXHAUSTED` (exit code of a blocked
operation) and a reason that names the budget, for example "open for 131 minutes, over the time
budget of 120", and it escalates through the workflow of its strategy. Blocking a session by hand
skips the check, so an agent can always stop a session that ran out of budget.

## Consequences

No session runs unbounded in time or money. The limits are set per project through governance, like
any other policy, and the reason in the session record says which one stopped it.
