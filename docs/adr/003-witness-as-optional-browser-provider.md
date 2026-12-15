# ADR-003: Witness as an optional browser provider

- Status: accepted
- Date: 2026-12-14

## Context

Some failures only show in a real browser. The investigation needs the network traffic of the
failing flow as an HTTP Archive (HAR), and any provider that writes HAR is enough. Witness is one of
them, and it also records where the flow first diverged from what was expected.

## Decision

The detector `witness` in `discovery/detectors/debugging-tools.xml` matches `witness.config.json`
and yields the finding `tools.browser.witness`. It is a finding of discovery, not a capability with
a command of its own.

The network-debugging skill has the rule `witness-run-when-configured`: when discovery reported
`tools.browser.witness`, the agent records the failing flow with a Witness run whose HAR report is
on, imports `.witness/runs/RUN/network.har` with `asdd har import`, and reads the run's
`failure.json` for the first divergence. Without Witness, any other provider of
`browser.network.capture` serves, such as Playwright or Chrome DevTools.

## Consequences

Projects that use Witness get their runs straight into the HAR workflow: import with secrets
redacted, anomalies, comparison and replay. Projects without it lose nothing; the same workflow
takes a HAR from any other provider.
