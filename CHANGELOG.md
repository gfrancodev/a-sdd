# Changelog

The format follows Keep a Changelog and the project follows Semantic Versioning.

## Unreleased

### Added

- Google Antigravity adapter, `--target antigravity`, at L5: a plugin with the manifest, logo,
  central skill, orchestrator agent, an always on rule, the MCP server and `hooks.json`. The
  `antigravity` hook protocol reads the nested `toolCall` (`run_command`, `write_file`,
  `edit_file`, `read_file`), takes the project from `cwd` or the first workspace path, answers
  `PreToolUse` with `allow`, `deny` or `force_ask`, `SessionStart` with `injectSteps` and `Stop`
  with `continue`. Discovery gains ten detectors, `asdd mcp servers` reads
  `~/.gemini/config/mcp_config.json` and `.agents/mcp_config.json` with `serverUrl`, and the
  installers and the evaluation harness matrix know `agy`.
- A task that fails its verification gets its debug session opened by the runtime, with the
  `verification` strategy, as `debugging.session.required-for` decides: on every failure,
  from the second failure of the same task, or never. Sessions are also limited by
  `debugging.session.max-minutes` and `debugging.session.max-cost-usd`, besides the hypothesis
  budget.
- MCP servers: `asdd mcp servers` lists the MCP servers each harness configures in the home of the
  user and in the project, at the locations of the detectors, with only their name, harness,
  scope, source, transport, executable base name, host and whether they are enabled; environment,
  headers, arguments and credentials never leave the reader. It also reports where it looked, the
  managed lists, the MCP trust policies and the number of tools A-SDD serves. The Studio API gains
  `GET /api/v1/mcp/servers` and `GET /api/v1/mcp/tools`, and the report keeps both.
- Witness as an optional browser provider: discovery reports `tools.browser.witness` in a project
  with `witness.config.json`, and the network-debugging skill imports the HAR its runs write.
- Protocol: constitution, conditions, state machines for project, demand, task, decision, delivery and resource, and the workflows fast path, lightweight, standard, advanced, milestone and delivery.
- Content: the central skill `a-sdd`, the orchestrator agent, 81 specialized skills, gates, lifecycle events, the hook registry, the capability registry, 193 governance policies in 22 domains, 5 profiles, 23 questionnaires, 572 discovery detectors and the XML glossary.
- Runtime `asdd`: plugin validation, governance compilation, demand and task flow with gates and evidence bound to the revision, hooks, capabilities, guards for tool use and completion, leases with write scopes.
- Discovery, questionnaires and decisions: `asdd init`, `discover`, `doctor`, `governance questions|answer|delegate` and the decision register.
- Specification and traceability: `spec new|validate`, `task add`, change control, `trace build|show`, checkpoints for recovery after a restart.
- Semantic base: registered and ad hoc XPath 3.1 queries, `resource show`, `index build|search`, skills read by section, agent routing.
- Workspace and Git: worktrees, branches, synchronization, the resource register, safe cleanup, Git hooks that coexist with husky, lefthook and pre-commit, and the delivery state.
- Update: `asdd update --dir DIR` writes again, with the current binary, every package installed in a directory, in the scope it was installed with and with backups.
- Audit: `asdd audit` lists the state changes and lifecycle events of the project or of one demand, newest first, and the Studio reads it.
- Metrics and budget: phase durations, task and evidence metrics, usage and cost per demand, and a budget that blocks the demand when governance enforces it.
- Evaluations: behavior scenarios on disposable fixtures, a deterministic judge, a harness and model matrix for scenarios played by an agent, and a baseline that detects regressions.
- Semantic assertions in Schematron for task graphs, decision registers, questionnaires, policy catalogs, specifications, evaluation datasets and gates.
- MCP server: `asdd mcp serve` offers 30 tools declared in `registries/tools.xml`, each one a command of the runtime with typed parameters that can never become flags.
- Studio report: `asdd studio export --output FILE [--demand D]` writes one HTML file that opens without the runtime, with the API answers inlined and a content security policy that allows nothing outside the file.
- Doctor and workspace: `asdd doctor` lists the harnesses the plugin has an adapter for, whether harness discovery found each one and what its adapter enforces; `asdd workspace status` lists every local branch with its upstream and distance; the document list of the Studio names the artifact of the registry each project document is.
- Studio: `asdd studio` serves the local interface on the loopback address, with a token for every change and an API that is the command line.
- Adapters and packages for nine harnesses, `asdd package`, `install` and `uninstall` with backups and a manifest, and the installers for Linux, macOS and Windows.
- Network captures: `asdd har import|list|summary|anomalies|query|request|waterfall|compare|report|replay|remove` sanitize an HTTP Archive on import (credentials, cookies, tokens, e-mail addresses, address passwords, binary bodies), keep it out of Git under `.sdd/local/har/`, find 16 kinds of anomaly and write a Playwright `routeFromHAR` snippet that replays it offline.
- Debug sessions: `asdd debug start|reproduce|hypothesis add|hypothesis test|root-cause|resolve|verify|block|list|show|strategy` record an investigation in `.sdd/demands/<demand>/debug/`, choose the strategy by signal and enforce the order: reproduction with evidence, one hypothesis at a time within `debugging.hypotheses.max`, a root cause only from a confirmed hypothesis, a resolution with its regression test and a verification with evidence.
- Tool routing: `asdd tool route` picks the capability that answers each need of `registries/tool-routing.xml` or reports the fallback, and `asdd tool recommend` lists the tools that would cover a missing capability, from the findings of discovery, without installing anything.
- Tool measures: `asdd metrics tools` reports the runs, success and failure rate, average latency and repeated failures of each capability, and the resolution rate and the time to root cause and to resolution of debug sessions, without reordering routing.
- Fourteen skills for debugging, network captures, browser and runtime inspection, profiling, incidents, regressions, evidence correlation and tool selection; the Network and Debugging views of the Studio; governance for debugging and tools; and two evaluation scenarios.
- `registries/commands.xml`, generated from the command tree and kept current by a test.
- Continuous integration: validation, tests on three systems, evaluations, security scans, mutation testing, installers, distributions and signed releases.

### Fixed

- The project area of the Studio top bar has the group role, so its label is valid while the bar is still empty; axe reported it intermittently when a view was checked before the project status arrived.
- The safe cleanup gate judges the resource being removed: a clean worktree is no longer kept because another resource of the same demand is not clean.

- `install.ps1` and `uninstall.ps1` accept a list of harnesses separated by commas, as the README shows, handle a single harness in strict mode and exit with 77 instead of failing when a confirmation is needed and nothing can answer it; `install.bat` passes the exit code of the installer through.
- The Studio server sends the interface as one joined script and compresses text and large answers, and the glossary no longer delays the first view: Lighthouse performance on the simulated mobile network went from 68 to 70 to 93 to 96.

### Changed

- A package installed for the user stays dormant in a project that did not adopt A-SDD, one with
  no A-SDD state and no package installed for the project itself: its hooks answer as an allowed
  call, with no guard, no orientation and nothing written. The always on rules of the Cursor and
  Antigravity packages say the same: they apply only in a workspace with a `.sdd` or an
  `.asdd-install` directory at its root.
- The Claude Code and Cursor packages carry the A-SDD logo in `assets/logo.png`, named by `icon`
  and `logo` in their manifests.
- The project is released under the MIT License; every package carries the `LICENSE` file and its manifest names the license and the repository `github.com/gfrancodev/a-sdd`.

### Security

- Guards deny `git push` with a `+` refspec, `git commit -n` and interactive Git commands, which skipped the hooks or waited for input.
- A master or task specification that still holds a `TODO:` of its skeleton no longer passes its validity gate.
- The minimum Go version is 1.26.12, which fixes three vulnerabilities of `net/http` reported by govulncheck.
