# Runtime architecture

This is the contract for anyone who adds a bounded context to the `asdd` runtime. Read it before writing Go code here. The content rules for XML and Markdown live in `docs/authoring.md`.

## Shape

- Module `github.com/gfrancodev/a-sdd`, Go 1.26, root package `asdd` embeds the plugin sources (`assets.go`, one `//go:embed` line per directory).
- Binary entry: `runtime/cmd/asdd/main.go` calls `cli.Run`.
- Layers under `runtime/internal/`:
  - `domain/entities`: plain data and their small methods. No I/O.
  - `domain/policies`: pure rules (governance compiler, condition evaluator, guards, secret firewall, task rules, workflow navigator).
  - `domain/factories`: build entities in a valid initial shape.
  - `domain/interfaces`: the ports. Small, neutral names, no vendor names.
  - `domain/errors`: one catalog file per context (`<context>_errors.go`), all registered in `catalog.go`.
  - `application/services`: orchestration shared by use cases of several contexts (the kernel).
  - `application/controls`: builtin providers and probes.
  - `application/usecases/<context>`: one use case per operation.
  - `infrastructure/<adapter>`: implementations of the ports (`xmlstore`, `xmlengine`, `sqlitestore`, `system`, `resources`).
  - `presentation/cli`: cobra commands. `presentation/responses`: output contracts and their mappers.
  - `composition`: the only package that knows concrete implementations.
  - `utilities`: static helpers (`Glob`, text).

## Rules of the code

These are checked in review. They are not optional.

1. A use case is a struct with dependencies injected through `NewXUseCase(...)` and one public method `Execute(ctx, input)`. `Execute` calls one private method per step, in order. A step never calls another step. Reads and writes are separate use cases.
2. A use case depends on interfaces of `domain/interfaces` and on kernel services, never on infrastructure.
3. No `else`, no `switch`, no `goto`. Use guard clauses, early returns and a strategy map (`map[Kind]func`) or a slice of cases when several conditions share a context.
4. No `any` and no `interface{}` values. Typed structs everywhere. XML persistence models are private structs of `infrastructure/xmlstore` that embed `modelMarker`.
5. Errors: `domainerrors.New(domainerrors.Identifier, "detail")` or `domainerrors.Wrap(identifier, err, "detail")`. Identifiers are SCREAMING_SNAKE_CASE constants in the catalog of the context, each with code, message, description, severity, HTTP status and exit code. Never return `fmt.Errorf` to the presentation. Add new identifiers to the catalog file of your context only.
6. Output: a use case returns domain or application structs. The command maps them with a named mapper, `responses.XMapper{}.ToResponse(result)`, and prints with `current.printer.Print(...)`. A response implements `Lines() []string` for text and has JSON tags in snake_case. Never build a response inside a use case or a command.
7. Names in English, never abbreviated, also in parameters. Go idioms `ctx` and `err` stay. Files in snake_case. No em dash, en dash or ellipsis character anywhere.
8. Comments: one doc comment per exported type and function. No comment walls inside bodies.
9. Constants for every literal that has meaning (paths, event ids, policy ids, messages reused).
10. `gofmt -l runtime/` prints nothing, `go vet ./runtime/...` is clean, `go build ./...` passes.

## Kernel services you build on

All are fields of `composition.Kernel` (`container.Kernel`):

| Field | What it gives |
|---|---|
| `Protocol` (`interfaces.ProtocolRepository`) | State machines, workflows, conditions, gates, events, hooks, capabilities, policy definitions, profiles, protocol policies (guards, patterns, parameters), all read from the plugin sources. |
| `Documents` (`interfaces.ProjectRepository`) | Project documents under `.sdd/`: project record, governance layers, demand, task graph, criteria, baseline, evidence register, verification, traceability, closure. |
| `Resolver` (`interfaces.CollectionDocuments`) | Parsed documents of a collection of `semantic/collections.xml` in a scope, and schema validation of a collection. |
| `Store` (`interfaces.StateStore`) | SQLite at `.sdd/state/asdd.db`: entity states, transition history, events, evidence, leases, counters, settings. The store is the authority; XML status attributes are projections. |
| `Sources` (`interfaces.WorkspaceStore`) | Files of the project root. `container.Project` is the same for `.sdd/`, `container.Machine` for `~/.a-sdd/`, `container.Resources` for the plugin sources. |
| `Runner`, `Revisions`, `Clock` | Processes (argv, no shell, scrubbed environment, bounded output), the content addressed revision of the working tree, time. |
| `Governance` | `Effective(ctx, demand)`, `Definition`, `Invalidate` after a layer changed. |
| `Facts` | `Facts(ctx, scope)`, `Holds(ctx, condition, scope)`, `Evaluator`. Facts are named `project.*`, `demand.*`, `task.*`, `governance.<policy>`. |
| `Capabilities` | `Catalog`, `Resolve`, `Run(ctx, id, BuiltinInput)`. |
| `Evidence` | `RecordRun`, `Attest`, `Publish`, `Verification`, `Firewall` (redaction). |
| `Hooks` | `Applicable(ctx, event, scope)`, `Emit(ctx, event, scope, payload)`. |
| `Gates` | `Evaluate`, `EvaluateAll`. |
| `Transitions` | `Move(ctx, TransitionRequest)`, `Current`, `Project`. Every state change of every entity goes through `Move`. |
| `Flow` | `Active(ctx, named)` demand, `Position(ctx, demand)`. |
| `Tasks` | `Snapshot(ctx, demand)`: task graph plus states. |
| `Guards`, `Verification`, `Readiness` | Tool use, completion and delegation guards; criteria runs, verification record and traceability; baseline and single task. |

Settings keys other contexts write are constants in `application/services/fact_service.go` (`SettingActiveDemand`, `SettingFingerprintCurrent`, `SettingOpenQuestions`, `SettingOpenDecisions`, `SettingBaselineTree`, `SettingTaskStartTree`).

## Adding a context without touching shared files

Several contexts are written in parallel, so nobody edits a shared list. Each context registers itself from its own files:

- **Commands**: create `presentation/cli/<context>_commands.go` with

  ```go
  func init() { commandRegistrations = append(commandRegistrations, registerDiscoveryCommands) }

  func registerDiscoveryCommands(root *cobra.Command, current *session) {
      commands := current.group(root, "discover", "Discover the machine, the harness and the project")
      // commands.AddCommand(...) or set RunE on a leaf command
  }
  ```

  `current.group` returns the existing group when another context created it, so adding a subcommand to `governance`, `hook`, `demand` or `workspace` needs no edit of their files. A top level leaf command is added with `root.AddCommand`.

- **Wiring**: create `composition/<context>.go` with a method on the container that builds the use cases of the context from `c.Kernel`:

  ```go
  type DiscoveryUseCases struct { Discover *discovery.DiscoverUseCase }

  func (c *Container) Discovery() DiscoveryUseCases { ... }
  ```

  Commands call `current.container.Discovery().Discover.Execute(...)`. Do not add fields to `Container` or `Kernel`.

- **Builtins and probes**: in the same composition file,

  ```go
  func init() { controlExtensions = append(controlExtensions, extendWorkspaceControls) }

  func extendWorkspaceControls(c *Container) {
      c.Kernel.Builtins["task.commit"] = ...   // interfaces.Builtin, keyed by provider ref
      c.Kernel.Probes["worktrees-clean"] = ... // interfaces.Probe, keyed by probe id
  }
  ```

- **Errors**: your context already has `domain/errors/<context>_errors.go`, registered in the catalog. Add identifiers there.
- **Ports**: add `domain/interfaces/<context>.go` with your own interfaces. Do not change existing interfaces; ask the integrator when one is missing something.
- **Embedded assets**: a new top level plugin directory needs one `//go:embed <directory>` line in `assets.go`.
- **New XML vocabulary**: schema in `schemas/xml/`, binding in `schemas/catalog.xml`, every new element in the glossary, collection in `semantic/collections.xml`. `asdd validate` must stay at zero blocking issues.

## Shared packages

`presentation/cli`, `presentation/responses`, `composition`, `domain/errors`, `domain/interfaces`, `domain/entities`, `domain/policies` and `application/services` are compiled by every context, so a broken file there breaks the binary for everyone.

- Add files, do not edit files of others. One file per context, named after the context (`discovery_commands.go`, `discovery_response.go`, `composition/discovery.go`).
- Prefix every package level identifier you add there with the name of your context (`discoveryScopeFlag`, `DiscoveryFindingMapper`), so two contexts never collide.
- Never leave a shared package broken. Write your use cases and adapters in your own packages first, then add the shared files and build at once. When the build fails because of your file, fix it before doing anything else.
- Never run `go mod tidy`, `go get -u` or anything that rewrites `go.mod` beyond adding the one module you need with `go get module@version`. `pongo2/v6`, `google/uuid`, `modelcontextprotocol/go-sdk`, `cobra`, `helium`, `yaml/v4` and `modernc.org/sqlite` are already there.
- When several contexts are built at the same time in one working tree, only the integrator commits: a context never runs `git commit`, `git stash`, `git checkout`, `git reset`, `git clean` or `git add`.

## Verifying

```bash
cd a-sdd                               # the root of the repository
gofmt -l runtime/                      # prints nothing
go vet ./runtime/...                   # clean
go build ./...                         # passes
go build -o <your scratch>/asdd ./runtime/cmd/asdd
<your scratch>/asdd validate           # plugin: passed, 0 blocking issues
go test ./runtime/... -race            # when tests exist for what you touched
```

Other contexts are being written in the same tree. When `go build ./...` fails in a package that is not yours, do not edit it: build and vet your own packages (`go build ./runtime/internal/application/usecases/<context>/...`), and retry the binary build a minute later.

A fixture project for manual runs can be made anywhere under your scratch directory: `git init`, a small source tree, `.sdd/project.xml` (see `schemas/xml/demand.xsd`, element `project`) and optionally `.sdd/capabilities.xml`. Never run the runtime with `--project` pointing at this repository in a way that writes state, and never write into the real home directory: set `ASDD_HOME` to a scratch directory when a command touches the machine store.

## Safety rules for runtime code

- A process is started with an argument vector, never through a shell, unless the provider declares `shell="true"`.
- Nothing destructive without the gate that guards it: no `git push --force`, no `git worktree remove --force`, no `git clean`, no `git reset --hard`, no branch deletion of unmerged work.
- Secrets never reach a document: pass text that comes from a process through `Evidence.Firewall` before writing it.
- The runtime never installs anything on the machine and never changes harness configuration outside the directory the user named.
- Unknown control means blocked: an unknown probe, check, provider or event fails closed.
