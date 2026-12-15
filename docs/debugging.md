# Debugging, network captures and tool routing

A failure is investigated with evidence, not guessed at. The runtime keeps the record of each
investigation, imports browser captures without their secrets and tells an agent which tool answers
a question before the agent reasons about it. The protocol behind it lives in
`protocol/debugging/strategies.xml` (strategies by signal and the prohibitions) and
`protocol/debugging/har-anomalies.xml` (the rules that find anomalies in a capture).

## Network captures

`asdd har` works on HTTP Archive files (HAR 1.2) recorded by a browser or by Playwright.

| Command | What it does |
|---|---|
| `asdd har import FILE [--label L] [--demand D]` | Sanitizes the capture and stores it as `HAR-NNN` under `.sdd/local/har/`, emits `har.imported` |
| `asdd har list` | The captures kept, newest last |
| `asdd har summary ID` | Requests, failures, client and server errors, duration, transfer, slowest requests, hosts, anomalies |
| `asdd har anomalies ID` | Only the anomalies, by severity, with the requests each one points to |
| `asdd har query ID [--method] [--status-min] [--status-max] [--url-contains] [--min-duration-ms] [--type] [--failed] [--limit]` | Requests that match every filter; at most 500 |
| `asdd har request ID REQ` | One request in full: sanitized headers, query, bodies, timings and redirect |
| `asdd har waterfall ID` | When each request started and how long it took, as text bars |
| `asdd har compare BEFORE AFTER` | Change in requests, duration and errors, anomalies fixed, new and kept, and the endpoints that changed |
| `asdd har report ID` | A Markdown report to attach to a pull request or an incident |
| `asdd har replay ID [--url-pattern GLOB]` | A Playwright `routeFromHAR` snippet that serves the capture offline |
| `asdd har remove ID` | Deletes the capture and its record |

### What is kept

The original file is read once and never copied. Before anything is written, the sanitizer:

- replaces the value of every header, query parameter and form field whose name looks like a
  credential (authorization, cookie, token, secret, password, key, session and similar) with
  `[REDACTED]`, and every cookie value;
- replaces bearer and basic credentials, JSON Web Tokens and e-mail addresses found in any value;
- removes the user and password part of every address;
- redacts JSON members with a credential name inside request and response bodies;
- drops binary (base64) bodies and truncates text bodies at 64 KiB;
- runs the evidence firewall of the project over the text that is left.

The number of values replaced is stored with the capture and shown by `summary` and the Studio.
`.sdd/local/` is ignored by Git: the init writes it in `.sdd/.gitignore`, and the store writes its
own `.gitignore` before the first capture, so a project initialized earlier is covered too.

### Governance

| Policy | Default | Meaning |
|---|---|---|
| `debugging.har.max-size-mb` | 100 | Larger files are refused before they are read |
| `debugging.har.retention-hours` | 24 | Older captures are removed at the next import |
| `debugging.har.replay-side-effects` | approval (protected) | A replay that reaches a real service needs the person and an isolated environment |

The snippet of `asdd har replay` answers every request from the capture and aborts any request
that is not in it (`notFound: 'abort'`, `update: false`), so the runtime never sends a write to a
real service. The policy binds an agent that would replay live: the `har-replay` skill asks first.

## Debug sessions

A session is the record of one investigation, stored in
`.sdd/demands/<demand>/debug/DEBUG-NNN.xml` and validated by its schema. The order is enforced:

1. `asdd debug start --signal S --symptom TEXT [--expected TEXT] [--task T]` opens the session and
   picks the strategy whose signals include `S` (`asdd debug strategy` lists them).
2. `asdd debug reproduce SESSION --status confirmed|not-reproduced [--evidence ID] [--note]`. A
   confirmed reproduction cites evidence.
3. `asdd debug hypothesis add SESSION --description TEXT`, only after the reproduction is recorded.
   At most `debugging.hypotheses.max` (default 5): one more blocks the session.
4. `asdd debug hypothesis test SESSION HYP --status confirmed|refuted|inconclusive --evidence ID`.
5. `asdd debug root-cause SESSION HYP --cause TEXT`, only from a confirmed hypothesis.
6. `asdd debug resolve SESSION --summary TEXT --regression-test NAME`.
7. `asdd debug verify SESSION --evidence ID` closes the session as verified.

`asdd debug block SESSION --reason TEXT` closes it as blocked. `list` and `show` read the sessions;
`show` also prints the next step the protocol expects. Evidence is an identifier of the evidence
register (`EV-...`) or of a capture (`HAR-...`); an identifier that does not exist is refused. Each
step emits its lifecycle event (`debug.started`, `debug.reproduced`, `debug.hypothesis.created`,
`debug.hypothesis.tested`, `debug.root-cause.confirmed`, `debug.fix.applied`,
`debug.regression.verified`, `debug.blocked`), and the text of every step goes through the evidence
firewall before it is written.

### Sessions the runtime opens by itself

When `asdd task verify` fails, the runtime opens the session of the failure itself, with the
`verification-failure` signal, bound to the task and with the failed criteria as the symptom, as
`debugging.session.required-for` decides:

| Value | When the runtime opens the session |
|---|---|
| `always` | On every failed verification of the task |
| `unknown-cause` (default) | From the second failed verification of the same task |
| `never` | Never |

A session still investigating the task is reused instead of opening another, and the instruction
of `asdd task verify` points to it. The number of verifications a task may fail is still
`quality.max-rework-attempts`; after it the task fails and waits for a decision.

### Budgets

Besides `debugging.hypotheses.max`, every change to a session is refused and the session is
blocked and escalated when it has been open longer than `debugging.session.max-minutes` (default
120) or when the usage its demand recorded with `asdd metrics record` since it opened costs more
than `debugging.session.max-cost-usd` (default 5). Blocking a session by hand is always allowed.

### Witness

Witness is an optional provider of browser scenarios. In a project with `witness.config.json`,
discovery reports `tools.browser.witness`; a Witness run writes the network of a flow to
`.witness/runs/RUN/network.har` and its first divergence to `failure.json`. The network-debugging
skill records the failing flow with Witness when it is configured and imports that capture with
`asdd har import`, which sanitizes it like any other. Without Witness, Playwright, Chrome DevTools
or any provider that writes HAR serves.

## Tool routing and recommendations

`registries/tool-routing.xml` names, for each need of an investigation, the capabilities that
answer it in order of preference and the fallback when none is available.

- `asdd tool route [NEED]` resolves each option against the capabilities of the machine and
  reports the one chosen. A need left with only its fallback emits `tool.unavailable`.
- `asdd tool recommend` matches the findings of the last discovery against
  `discovery/recommendations.xml` and lists the tools that would answer a capability no provider
  covers yet, with the reason. It installs nothing: it states the value of `tools.installation`
  (approval by default, protected) and, for each candidate, whether it needs an installation at all
  (a native tool of the harness does not). `tools.recommendations.enabled` turns it off. It emits
  `tool.recommended`.

## Measures

`asdd metrics tools [--demand D]` measures, from what the runtime recorded, the project or one
demand:

- each capability that ran: runs, passed, failed, success and failure rate, average latency, and
  repeated failures (a failure that follows a failure of the same capability on the same revision,
  the same thing run again without a change);
- debugging: sessions verified, blocked and open, hypotheses, the resolution rate (verified of the
  closed sessions) and the average time from the opening of a session to its root cause and to its
  resolution. Each session keeps the time of those steps (`at` on `root-cause`, `resolution` and
  `verification`); a session written before has no time and is not a sample.

The measures are reported and never reorder routing: the route stays deterministic and auditable.
The `tool-routing` skill reads them before running a failed capability again. Tokens and context
spent per tool are not measured, because the harness, not the runtime, sees them.

## Skills

The `debugging` skill orchestrates an investigation and hands each signal to a specialist:
`network-debugging`, `har-analysis`, `har-replay`, `browser-debugging`, `runtime-inspection`,
`profiling`, `regression-analysis`, `incident-analysis`, `evidence-correlation` and
`root-cause-analysis`. `tool-routing`, `tool-recommendation` and `mcp-discovery` choose the tools.

## Studio and MCP

The Studio shows the captures in the Network view and the sessions of a demand in the Debugging
view (see `docs/studio-api.md`). The MCP server offers `asdd_har_analyze`, `asdd_har_query`,
`asdd_har_compare`, `asdd_route_tool` and `asdd_debug_session`, all read only.

## Decisions

- [ADR-001: Automatic investigation of failed verifications](adr/001-automatic-investigation.md)
- [ADR-002: Time and cost budgets for debug sessions](adr/002-debug-session-budgets.md)
- [ADR-003: Witness as an optional browser provider](adr/003-witness-as-optional-browser-provider.md)
