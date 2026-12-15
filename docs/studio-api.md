# Studio contract

The Studio is the optional local view of a project governed by A-SDD. It has two halves that meet in this document: a server inside the `asdd` binary (`asdd studio`) and a static interface under `studio/` (HTML, CSS, vanilla JavaScript, Web Components, SVG, no framework, no build step, no external request).

The plugin works without it. Nothing in the Studio can do what the runtime refuses.

## Principles

1. **The API is the command line.** Every read endpoint returns exactly the JSON of the command named next to it, produced by the same mapper. There is no second model.
2. **XML is rendered on the client.** Documents travel as XML text and the interface maps each known element to a component. Unknown elements fall back to a generic tree. No LLM takes part.
3. **Loopback only.** The server binds to `127.0.0.1` and refuses any `Host` or `Origin` that is not its own address.
4. **Writes are few and guarded.** Only answering a question and resolving a decision change anything. They need the session token and go through the same use cases as the command line, as the authority `user`.
5. **Secrets never travel.** Every document passes through the secret firewall of the runtime before it is served, and the interface never renders a value of an element or attribute the glossary marks as secret.

## Server

`asdd studio [--port <n>] [--no-open]` serves the interface and the API, prints the address with the session token and stays in the foreground. Port 0 picks a free port. `asdd studio export --demand <D> --output <file.html>` writes a self contained report.

Headers on every response: `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Cross-Origin-Opener-Policy: same-origin`, `Cache-Control: no-store` for the API.

Errors use the catalog of the runtime: `{"error": {"identifier": "DEMAND_NOT_FOUND", "code": 1901, "message": "The demand does not exist.", "detail": "DEMAND-009"}}` with the HTTP status of the entry.

### Session

`GET /api/v1/session` returns `{"token": "...", "project": "...", "version": "..."}` only to a request whose `Origin` is the server itself or absent with `Sec-Fetch-Site: same-origin`. Write requests send the token in the header `X-ASDD-Token`. A write without it answers 403 with `STUDIO_TOKEN_REQUIRED`.

### Read endpoints

| Endpoint | Same JSON as |
|---|---|
| `GET /healthz`, `GET /readyz` | plain `ok`, no version in the path |
| `GET /api/v1/status` | `asdd status --json` |
| `GET /api/v1/demands` | `asdd demand list --json` |
| `GET /api/v1/demands/{demand}` | `asdd demand next --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/tasks` | `asdd task list --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/evidence` | `asdd evidence list --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/evidence/{evidence}` | `asdd evidence show {evidence} --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/metrics` | first item of `asdd metrics show --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/decisions` | `asdd decision list --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/trace` | `asdd trace show --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/checkpoint` | `asdd checkpoint restore --demand {demand} --json` |
| `GET /api/v1/governance` | `asdd governance show --json` |
| `GET /api/v1/governance/questions` | `asdd governance questions --json` |
| `GET /api/v1/hooks` | `asdd hook list --json` |
| `GET /api/v1/gates` | `asdd gate list --json` |
| `GET /api/v1/capabilities` | `asdd capability list --json` |
| `GET /api/v1/evaluations` | `asdd eval list --json` |
| `GET /api/v1/skills` | `asdd skill list --json` |
| `GET /api/v1/agents` | `asdd agent list --json` |
| `GET /api/v1/mcp/servers` | `asdd mcp servers --json`: the MCP servers of each harness and of the project with only name, harness, scope, source, transport, executable, host, enabled and asdd, every location examined, the managed lists and the two trust policies |
| `GET /api/v1/mcp/tools` | `asdd mcp tools --json`: the tools A-SDD serves over MCP |
| `GET /api/v1/workspace` | `asdd workspace status --json`, with `branches`: every local branch with its upstream, ahead, behind and worktree |
| `GET /api/v1/environment` | `asdd doctor --json`, with `harnesses`: id, name, detected, version, integration (L1 to L5), verification, enforces, missing, limitations |
| `GET /api/v1/audit` | `asdd audit --json`: transitions and events, newest first |
| `GET /api/v1/metrics` | `asdd metrics show --all --json` |
| `GET /api/v1/network/captures` | `asdd har list --json` |
| `GET /api/v1/network/captures/{capture}` | `asdd har summary {capture} --json` |
| `GET /api/v1/network/captures/{capture}/requests` | `asdd har query {capture} --limit 500 --json` |
| `GET /api/v1/network/captures/{capture}/requests/{request}` | `asdd har request {capture} {request} --json` |
| `GET /api/v1/network/captures/{capture}/waterfall` | `asdd har waterfall {capture} --json` |
| `GET /api/v1/network/compare?before={before}&after={after}` | `asdd har compare {before} {after} --json` |
| `GET /api/v1/debug/strategies` | `asdd debug strategy --json` |
| `GET /api/v1/demands/{demand}/debug` | `asdd debug list --demand {demand} --json` |
| `GET /api/v1/demands/{demand}/debug/{session}` | `asdd debug show {session} --demand {demand} --json` |

### Documents

`GET /api/v1/documents?scope=project|plugin` lists the XML documents the interface may open: `{"documents": [{"path": "demands/DEMAND-001/master.xml", "root": "specification", "artifact": "master-specification", "title": "...", "demand": "DEMAND-001"}]}`. Paths are relative to `.sdd/` for the project scope and to the plugin root for the plugin scope.

`GET /api/v1/documents/content?scope=project|plugin&path=<path>` returns the document as `application/xml`, redacted and bounded in size. A path outside the listed documents answers 404. Markdown skills return only their XML body.

`GET /api/v1/glossary` returns `{"elements": [{"name": "decision", "category": "...", "context": ["..."], "definition": "...", "semantics": "...", "attributes": [{"name": "id", "type": "identifier", "required": true, "description": "..."}]}], "concepts": [...]}` from `glossary/*.xml`.

`GET /api/v1/renderers` returns `{"renderers": [{"element": "decision", "component": "decision-card", "view": "decisions"}], "fallback": "generic-xml-tree"}` from `registries/renderers.xml`.

### Events

`GET /api/v1/events` is a server sent event stream. Each lifecycle event the runtime records becomes `event: lifecycle` with `data: {"sequence": 42, "event": "task.verified", "demand": "DEMAND-001", "task": "TASK-003", "at": "2026-12-14T12:00:00Z"}`. A comment line every 20 seconds keeps the connection alive. The interface refetches what the event touches; it never patches state from the event body.

### Write endpoints

| Endpoint | Body | Does |
|---|---|---|
| `POST /api/v1/governance/questions/{question}/answer` | `{"value": "...", "rationale": "..."}`, rationale optional | `asdd governance answer --authority=user --rationale=... -- {question} {value}` |
| `POST /api/v1/governance/questions/{question}/delegate` | `{"rationale": "..."}`, optional | `asdd governance delegate --authority=user --rationale=... -- {question}` |
| `POST /api/v1/demands/{demand}/decisions/{decision}/resolve` | `{"option": "...", "rationale": "..."}`, rationale optional | `asdd decision resolve --authority=user --demand={demand} --rationale=... -- {decision} {option}` |

They answer `200` with the JSON the command prints with `--json`, the same answer the terminal gives, and the interface reads the affected endpoints again instead of trusting it. A refusal answers with the status of its identifier in the error catalog and the body `{"error": {"identifier", "code", "message", "detail", "severity"}}`. A body key that the route does not declare, a missing required field or a value longer than the limit is refused before any command runs. Nothing else is writable: no policy editor, no specification editor, no state change.

## Interface

`studio/` holds `index.html`, `manifest.json`, `styles/` (tokens, reset, layout, components, utilities, themes light and dark), `core/` (app, router, store, events, api, xml-parser, renderer, renderer-registry, sanitizer, permissions), `components/`, `views/`, `renderers/`, `exports/` and `assets/`. ES modules loaded by the browser as they are.

### Views

| View | Source |
|---|---|
| Overview | status, demands, metrics: the demand floor (each demand an orb of its tasks with a progress ring, in a canvas with a list of buttons as its accessible equivalent), a drawer with the story, attention and timeline of the chosen demand, metric pills, live activity and time in phase |
| Projects | status (one project per server; the view lists the demands of the project and explains how to open another project) |
| Environment, Harnesses | environment |
| Governance | governance, with origin and status of each policy |
| Questionnaires | governance/questions, with answer and delegate |
| Brainstorming, Planning, Specifications | documents of the demand (master specification and task specifications), rendered and as source |
| Tasks | tasks: dependency graph as a constellation in SVG, first, and board by state, with a progress ring of the demand |
| Decisions | decisions, with resolve |
| Agents, Skills | agents, skills |
| Worktrees, Branches, Delivery | workspace, demand view (delivery state) |
| Hooks, Gates | hooks, gates, demand view (exit gates with each check) |
| Quality, Security | evidence filtered by capability category, gates |
| Evidence | evidence list and detail with the stored output |
| Traceability | trace |
| Costs | metrics |
| Audit | events, evidence and transitions in time order |
| Glossary | glossary, searchable |
| Debugging | debug sessions of the demand: reproduction, hypotheses with their evidence, root cause, resolution, next step and the steps of the strategy, with a radial face of the session: hypotheses as rays and a ring of its five stages |
| Network | network captures: anomalies, requests with the sanitized detail of one, waterfall of glowing bars with anomaly markers, first, and the comparison with another capture |

### Rendering rules

- Parse with `DOMParser` as `application/xml`. A parser error shows the source and the error, never a partial render.
- Build DOM with `createElement` and `textContent` only. Never `innerHTML`, never `eval`, no inline event attribute, no inline style attribute (the content security policy forbids them).
- Links from documents are rendered as text unless they are relative paths to another listed document.
- Every element with a renderer shows a way to see its XML source.

### Snapshot mode

When `window.__ASDD_SNAPSHOT__` exists the interface reads every endpoint from it (`{"/api/v1/status": {...}, "/api/v1/documents/content?scope=project&path=...": "<xml...>"}`), hides everything that writes and opens no event stream. `asdd studio export` produces one HTML file with styles, scripts and the snapshot inlined; for that file the content security policy is a `meta` element that allows the inline blocks by hash.

### Delivery

The server sends the interface as one script: the entry document loads `studio.bundle.js`, the
modules joined in dependency order the same way `asdd studio export` joins them, instead of a
chain of 74 module requests. The modules stay available at their own paths, and when they cannot
be joined the entry document is sent as it is and the browser loads them itself. Text files and
any API answer of 1 KiB or more are compressed with gzip when the browser accepts it; the event
stream is never compressed. The glossary, which only the redaction of documents needs, is asked
for after the first view is drawn, and a document waits for it before it shows.

### Quality bar

Keyboard reachable, visible focus, WCAG AA contrast in both themes, `prefers-reduced-motion` and `prefers-color-scheme` respected, responsive from 360 pixels, no layout shift on data refresh, Lighthouse 100 in accessibility, best practices and SEO on the served interface and at least 90 in performance on its simulated mobile network.
