// Package testsupport builds throwaway A-SDD projects and drives the runtime in process.
//
// What it offers to the tests of every bounded context:
//
//   - Isolate points the home, the Git configuration and the A-SDD locations at temporary
//     directories, so a test never touches the real home, this repository or the network.
//   - NewProject creates a Git repository with a tiny Go module, one commit and a ready
//     .sdd directory. Options choose the profile and the capability providers; the default
//     providers are cheap shell commands (ShellCapabilities), GoCapabilities runs the real
//     toolchain of the fixture.
//   - Project.Run runs the command line through cli.Run with --project and returns the exit
//     code, the standard output and the standard error. Project.RunJSON adds --json and
//     Project.Must fails the test when the command does not exit with zero.
//   - Project.Container opens the composition container of the project for service tests.
//   - Project.FastPathDemand takes a new demand to the execution phase with TASK-001 ready;
//     Project.WriteTaskGraph writes tasks.xml by hand; Project.TaskState and
//     Project.DemandState read the state the runtime holds.
//   - Result.Expect asserts the exit code and fragments of the output; Result.Document
//     decodes the JSON output.
//   - Clock is a clock a test moves by hand; Runner is a process runner that records the
//     requests and answers with scripted results.
//
// A test of package foo imports it from the external test package foo_test, because the
// helper imports the command line and the composition root.
package testsupport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/composition"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/cli"
)

const (
	// DefaultProfile is the governance profile of a fixture that does not choose one.
	DefaultProfile = "startup"
	// VerdictFile is the file the shell test capabilities read: they pass while it holds "ok".
	VerdictFile = "verdict.txt"
	// SourceFile is the tracked source file of the fixture.
	SourceFile = "calc.go"

	projectDocument = `<project id="fixture" version="1.0" protocol="1.0" profile="%s" state="ready" initialized-at="2026-12-14T00:00:00Z"><name>fixture</name><repository vcs="git" default-branch="main"/></project>` + "\n"
	moduleSource    = "module example.com/fixture\n\ngo 1.22\n"
	calcSource      = "package fixture\n\n// Add returns the sum of two numbers.\nfunc Add(first int, second int) int { return first + second }\n"
	calcTestSource  = "package fixture\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"wrong sum\")\n\t}\n}\n"
	fallbackKind    = "quality"
	directoryMode   = 0o755
	fileMode        = 0o644
)

var (
	toolchainOnce     sync.Once
	toolchainSettings map[string]string
	capabilityKinds   = map[string]bool{"test": true, "build": true, "quality": true}
)

// Options choose what a fixture project looks like.
type Options struct {
	// Profile is the governance profile of the project. Empty means DefaultProfile.
	Profile string
	// Capabilities maps a capability to the command of its project provider. Nil means ShellCapabilities.
	Capabilities map[string][]string
	// WithoutRepository leaves the directory outside Git.
	WithoutRepository bool
	// WithoutProjectDocument leaves .sdd without project.xml, as a project that was never initialized.
	WithoutProjectDocument bool
}

// Project is a throwaway project a test owns.
type Project struct {
	Root string
	test testing.TB
}

// Result is what one run of the command line produced.
type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

// Combined returns the standard output followed by the standard error.
func (r Result) Combined() string {
	return r.Stdout + r.Stderr
}

// Expect fails the test unless the run ended with the exit code and its output, standard
// output and standard error together, contains every fragment. It returns the result.
func (r Result) Expect(t testing.TB, exitCode int, fragments ...string) Result {
	t.Helper()
	if r.ExitCode != exitCode {
		t.Fatalf("exit code %d, expected %d\nstdout:\n%s\nstderr:\n%s", r.ExitCode, exitCode, r.Stdout, r.Stderr)
	}
	for _, fragment := range fragments {
		if !strings.Contains(r.Combined(), fragment) {
			t.Fatalf("expected the output to contain %q\nstdout:\n%s\nstderr:\n%s", fragment, r.Stdout, r.Stderr)
		}
	}
	return r
}

// Document decodes the standard output as one JSON object.
func (r Result) Document(t testing.TB) map[string]json.RawMessage {
	t.Helper()
	document := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(r.Stdout), &document); err != nil {
		t.Fatalf("the standard output is not one JSON object: %v\n%s", err, r.Stdout)
	}
	return document
}

// TaskFixture describes one task of a task graph written by hand.
type TaskFixture struct {
	ID           string
	Dependencies []string
	WriteScope   []string
	Optional     bool
}

// ShellCapabilities are providers that cost nothing: the tests pass while VerdictFile holds "ok".
func ShellCapabilities() map[string][]string {
	return map[string][]string{
		"test.unit":      {"grep", "-q", "ok", VerdictFile},
		"test.all":       {"grep", "-q", "ok", VerdictFile},
		"build.compile":  {"true"},
		"quality.format": {"true"},
		"quality.lint":   {"true"},
	}
}

// GoCapabilities are providers that run the real toolchain of the fixture module.
func GoCapabilities() map[string][]string {
	return map[string][]string{
		"test.unit":      {"go", "test", "./..."},
		"test.all":       {"go", "test", "./..."},
		"build.compile":  {"go", "build", "./..."},
		"quality.format": {"gofmt", "-l", "."},
		"quality.lint":   {"go", "vet", "./..."},
	}
}

// Isolate points every location the runtime and Git read at temporary directories and
// returns the temporary home. The Go caches keep their real location so the toolchain stays warm.
func Isolate(t testing.TB) string {
	t.Helper()
	settings := toolchain()
	home := t.TempDir()
	isolated := map[string]string{
		"HOME":                home,
		"XDG_CONFIG_HOME":     filepath.Join(home, ".config"),
		"ASDD_HOME":           filepath.Join(home, ".a-sdd"),
		"ASDD_PLUGIN_ROOT":    "",
		"ASDD_PROJECT_ROOT":   filepath.Join(home, "no-project"),
		"ASDD_AGENT":          "",
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_SYSTEM":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_TERMINAL_PROMPT": "0",
		"GOPROXY":             "off",
		"GOTOOLCHAIN":         "local",
		"GOFLAGS":             "",
	}
	for name, value := range settings {
		isolated[name] = value
	}
	for name, value := range isolated {
		t.Setenv(name, value)
	}
	return home
}

// NewProject creates an isolated fixture project.
func NewProject(t testing.TB, options Options) *Project {
	t.Helper()
	Isolate(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve the fixture directory: %v", err)
	}
	project := &Project{Root: root, test: t}
	project.Write("go.mod", moduleSource)
	project.Write(SourceFile, calcSource)
	project.Write("calc_test.go", calcTestSource)
	project.Write(VerdictFile, "ok\n")
	if !options.WithoutRepository {
		project.Git("init", "--quiet", "--initial-branch", "main")
		project.Commit("initial commit")
	}
	if !options.WithoutProjectDocument {
		project.Write(".sdd/project.xml", fmt.Sprintf(projectDocument, firstNonEmpty(options.Profile, DefaultProfile)))
	}
	capabilities := options.Capabilities
	if capabilities == nil {
		capabilities = ShellCapabilities()
	}
	project.WriteCapabilities(capabilities)
	return project
}

// Path returns the absolute path of a file of the project.
func (p *Project) Path(relative string) string {
	return filepath.Join(p.Root, filepath.FromSlash(relative))
}

// Write creates or replaces a file of the project.
func (p *Project) Write(relative string, content string) {
	p.test.Helper()
	path := p.Path(relative)
	if err := os.MkdirAll(filepath.Dir(path), directoryMode); err != nil {
		p.test.Fatalf("create the directory of %s: %v", relative, err)
	}
	if err := os.WriteFile(path, []byte(content), fileMode); err != nil {
		p.test.Fatalf("write %s: %v", relative, err)
	}
}

// Append adds content to the end of a file of the project.
func (p *Project) Append(relative string, content string) {
	p.test.Helper()
	p.Write(relative, p.Read(relative)+content)
}

// Read returns the content of a file of the project.
func (p *Project) Read(relative string) string {
	p.test.Helper()
	content, err := os.ReadFile(p.Path(relative))
	if err != nil {
		p.test.Fatalf("read %s: %v", relative, err)
	}
	return string(content)
}

// Exists tells whether a file or directory of the project exists.
func (p *Project) Exists(relative string) bool {
	_, err := os.Stat(p.Path(relative))
	return err == nil
}

// Git runs Git inside the project and returns its trimmed output.
func (p *Project) Git(arguments ...string) string {
	p.test.Helper()
	identity := []string{"-c", "user.name=Fixture", "-c", "user.email=fixture@example.com", "-c", "commit.gpgsign=false"}
	command := exec.Command("git", append(identity, arguments...)...)
	command.Dir = p.Root
	output, err := command.CombinedOutput()
	if err != nil {
		p.test.Fatalf("git %s: %v\n%s", strings.Join(arguments, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

// Commit stages every source file outside .sdd and commits it.
func (p *Project) Commit(message string) {
	p.test.Helper()
	p.Git("add", "--all", "--", ".", ":(exclude).sdd")
	p.Git("commit", "--quiet", "--message", message)
}

// WriteCapabilities replaces .sdd/capabilities.xml with one command provider per capability.
func (p *Project) WriteCapabilities(capabilities map[string][]string) {
	p.test.Helper()
	identifiers := []string{}
	for identifier := range capabilities {
		identifiers = append(identifiers, identifier)
	}
	sort.Strings(identifiers)
	document := &strings.Builder{}
	document.WriteString(`<capabilities id="project.capabilities" version="1.0">` + "\n")
	for _, identifier := range identifiers {
		document.WriteString(capabilityElement(identifier, capabilities[identifier]))
	}
	document.WriteString("</capabilities>\n")
	p.Write(".sdd/capabilities.xml", document.String())
}

// Run runs the command line against the project.
func (p *Project) Run(arguments ...string) Result {
	p.test.Helper()
	return RunCommandLine(append([]string{"--project", p.Root}, arguments...)...)
}

// RunJSON runs the command line against the project with the JSON output.
func (p *Project) RunJSON(arguments ...string) Result {
	p.test.Helper()
	return RunCommandLine(append([]string{"--project", p.Root, "--json"}, arguments...)...)
}

// Must runs the command line and fails the test when the exit code is not zero.
func (p *Project) Must(arguments ...string) Result {
	p.test.Helper()
	result := p.Run(arguments...)
	if result.ExitCode != 0 {
		p.test.Fatalf("asdd %s: exit code %d\nstdout:\n%s\nstderr:\n%s", strings.Join(arguments, " "), result.ExitCode, result.Stdout, result.Stderr)
	}
	return result
}

// Container opens the composition container of the project and closes it with the test.
func (p *Project) Container() *composition.Container {
	p.test.Helper()
	container := composition.NewContainer(composition.Options{ProjectRoot: p.Root})
	p.test.Cleanup(func() { _ = container.Close() })
	return container
}

// FastPathDemand creates a demand with the criteria as attestation criteria, classifies it
// into the fast path and advances it to execution, where TASK-001 is ready to start.
func (p *Project) FastPathDemand(criteria ...string) {
	p.test.Helper()
	create := []string{"demand", "create", "--title", "Fixture demand", "--objective", "Change the fixture"}
	for _, criterion := range criteria {
		create = append(create, "--criterion", criterion)
	}
	p.Must(create...)
	p.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	p.Must("demand", "advance")
	p.Must("task", "next")
}

// WriteTaskGraph writes tasks.xml of a demand by hand, as the planning phase would.
func (p *Project) WriteTaskGraph(demand string, tasks ...TaskFixture) {
	p.test.Helper()
	document := &strings.Builder{}
	fmt.Fprintf(document, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<task-graph demand=\"%s\" version=\"1.0\">\n", demand)
	for _, task := range tasks {
		document.WriteString(taskElement(task))
	}
	document.WriteString("</task-graph>\n")
	p.Write(".sdd/demands/"+demand+"/tasks.xml", document.String())
}

// TaskState returns the state of a task of the active demand, read through the command line.
func (p *Project) TaskState(task string) string {
	p.test.Helper()
	board := struct {
		Tasks []struct {
			ID    string `json:"id"`
			State string `json:"state"`
		} `json:"tasks"`
	}{}
	result := p.RunJSON("task", "list")
	if err := json.Unmarshal([]byte(result.Stdout), &board); err != nil {
		p.test.Fatalf("read the task board: %v\n%s%s", err, result.Stdout, result.Stderr)
	}
	for _, listed := range board.Tasks {
		if listed.ID == task {
			return listed.State
		}
	}
	p.test.Fatalf("the task %s is not on the board:\n%s", task, result.Stdout)
	return ""
}

// DemandState returns the state of the active demand, read through the command line.
func (p *Project) DemandState() string {
	p.test.Helper()
	view := struct {
		Demand struct {
			State string `json:"state"`
		} `json:"demand"`
	}{}
	result := p.RunJSON("demand", "status")
	if err := json.Unmarshal([]byte(result.Stdout), &view); err != nil {
		p.test.Fatalf("read the demand: %v\n%s%s", err, result.Stdout, result.Stderr)
	}
	return view.Demand.State
}

// RunCommandLine runs the command line in process. Prefer Project.Run, which always names the project.
func RunCommandLine(arguments ...string) Result {
	output, errors := &bytes.Buffer{}, &bytes.Buffer{}
	code := cli.Run(arguments, output, errors)
	return Result{ExitCode: code, Stdout: output.String(), Stderr: errors.String()}
}

// Clock is a clock that only moves when the test moves it.
type Clock struct {
	mutex   sync.Mutex
	current time.Time
}

// NewClock creates a clock stopped at the given instant.
func NewClock(start time.Time) *Clock {
	return &Clock{current: start.UTC()}
}

// Now returns the instant the clock is stopped at.
func (c *Clock) Now() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.current
}

// Advance moves the clock forward.
func (c *Clock) Advance(duration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.current = c.current.Add(duration)
}

// Runner is a process runner that starts nothing: it records each request and answers
// with the result scripted for the command, or with a successful empty result.
type Runner struct {
	mutex    sync.Mutex
	requests []interfaces.ProcessRequest
	// Results maps a command, joined by spaces, to its scripted result.
	Results map[string]interfaces.ProcessResult
	// Failures maps a command, joined by spaces, to the error its start returns.
	Failures map[string]error
	// Missing lists the executables Available reports as absent.
	Missing map[string]bool
}

// Run records the request and returns the scripted result.
func (r *Runner) Run(_ context.Context, request interfaces.ProcessRequest) (interfaces.ProcessResult, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.requests = append(r.requests, request)
	key := strings.Join(request.Command, " ")
	if failure, failing := r.Failures[key]; failing {
		return interfaces.ProcessResult{}, failure
	}
	if result, scripted := r.Results[key]; scripted {
		return result, nil
	}
	return interfaces.ProcessResult{Started: true}, nil
}

// Available tells whether the executable was not declared missing.
func (r *Runner) Available(name string) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return !r.Missing[name]
}

// Requests returns the requests received so far.
func (r *Runner) Requests() []interfaces.ProcessRequest {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return append([]interfaces.ProcessRequest{}, r.requests...)
}

func capabilityElement(identifier string, command []string) string {
	kind := strings.SplitN(identifier, ".", 2)[0]
	if !capabilityKinds[kind] {
		kind = fallbackKind
	}
	element := &strings.Builder{}
	fmt.Fprintf(element, `  <capability id="%s" category="%s" evidence="true"><provider type="command" origin="project" priority="50" confidence="high"><command>`, identifier, kind)
	for _, argument := range command {
		fmt.Fprintf(element, "<arg>%s</arg>", escape(argument))
	}
	element.WriteString("</command></provider></capability>\n")
	return element.String()
}

func taskElement(task TaskFixture) string {
	element := &strings.Builder{}
	required := ""
	if task.Optional {
		required = ` required="false"`
	}
	fmt.Fprintf(element, `  <task id="%s" status="pending" priority="medium"%s><title>%s</title><objective>Objective of %s</objective>`, task.ID, required, task.ID, task.ID)
	if len(task.Dependencies) > 0 {
		element.WriteString("<dependencies>")
	}
	for _, dependency := range task.Dependencies {
		fmt.Fprintf(element, `<task-ref id="%s"/>`, dependency)
	}
	if len(task.Dependencies) > 0 {
		element.WriteString("</dependencies>")
	}
	if len(task.WriteScope) > 0 {
		element.WriteString("<write-scope>")
	}
	for _, path := range task.WriteScope {
		fmt.Fprintf(element, "<path>%s</path>", escape(path))
	}
	if len(task.WriteScope) > 0 {
		element.WriteString("</write-scope>")
	}
	fmt.Fprintf(element, "<deliverables><deliverable>%s</deliverable></deliverables></task>\n", task.ID)
	return element.String()
}

func escape(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}

// toolchain reads where the Go toolchain keeps its caches before the home changes.
func toolchain() map[string]string {
	toolchainOnce.Do(func() {
		toolchainSettings = map[string]string{}
		names := []string{"GOCACHE", "GOPATH", "GOMODCACHE"}
		output, err := exec.Command("go", append([]string{"env"}, names...)...).Output()
		if err != nil {
			return
		}
		values := strings.Split(strings.TrimSpace(string(output)), "\n")
		for index, name := range names {
			if index < len(values) && values[index] != "" {
				toolchainSettings[name] = values[index]
			}
		}
	})
	return toolchainSettings
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
