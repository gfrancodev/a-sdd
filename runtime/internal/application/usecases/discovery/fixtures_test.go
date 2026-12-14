package discovery_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/discovery"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	infrastructurediscovery "github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/discovery"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

const (
	archiveMarker    = "-- "
	archiveClosing   = " --"
	repositoryRoot   = "../../../../.."
	fixtureDirectory = 0o755
	fixtureFile      = 0o644
)

// referenceExecutables are the tools that were on the search path of the machine where the
// author of the detectors recorded the expectations of the three reference projects.
var referenceExecutables = []string{
	"apt-get", "bash", "cargo", "cargo-clippy", "claude", "codex", "copilot", "cursor", "cursor-agent", "docker", "gh", "git",
	"gitleaks", "go", "gofmt", "gremlins", "grok", "java", "jq", "make", "mypy", "node", "npm", "npx", "opencode", "osv-scanner",
	"pip", "pip3", "pnpm", "python", "python3", "ruby", "ruff", "rustc", "rustfmt", "semgrep", "sh", "trivy", "uv",
}

// scriptedRunner is a process runner that knows a fixed set of executables and answers
// every command with the output scripted for its first argument.
type scriptedRunner struct {
	available map[string]bool
	outputs   map[string]string
	requests  []interfaces.ProcessRequest
}

func newScriptedRunner(executables []string, outputs map[string]string) *scriptedRunner {
	runner := &scriptedRunner{available: map[string]bool{}, outputs: outputs}
	for _, executable := range executables {
		runner.available[executable] = true
	}
	return runner
}

func (r *scriptedRunner) Run(_ context.Context, request interfaces.ProcessRequest) (interfaces.ProcessResult, error) {
	r.requests = append(r.requests, request)
	return interfaces.ProcessResult{Output: []byte(r.outputs[request.Command[0]]), Started: true, Duration: time.Millisecond}, nil
}

func (r *scriptedRunner) Available(name string) bool { return r.available[name] }

// definedVariables is an environment where only the listed variables are set.
type definedVariables map[string]bool

func (v definedVariables) Defined(name string) bool { return v[name] }

// pluginCatalog reads the detectors of this repository, the same files the binary embeds.
func pluginCatalog(t *testing.T) *xmlstore.DiscoveryCatalog {
	t.Helper()
	root, err := filepath.Abs(repositoryRoot)
	if err != nil {
		t.Fatalf("resolve the plugin root: %v", err)
	}
	return xmlstore.NewDiscoveryCatalog(resources.NewDirectoryStore(root))
}

// materialize writes a text archive of testdata into a temporary directory. An archive is
// a list of files, each one introduced by a line of the form "-- path --".
func materialize(t *testing.T, archive string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", archive))
	if err != nil {
		t.Fatalf("read the archive %s: %v", archive, err)
	}
	root := t.TempDir()
	current, body := "", []string{}
	flush := func() {
		if current == "" {
			return
		}
		writeFixture(t, root, current, strings.Join(body, "\n"))
	}
	for _, line := range strings.Split(strings.TrimSuffix(string(content), "\n"), "\n") {
		if strings.HasPrefix(line, archiveMarker) && strings.HasSuffix(line, archiveClosing) {
			flush()
			current, body = strings.TrimSuffix(strings.TrimPrefix(line, archiveMarker), archiveClosing), []string{}
			continue
		}
		body = append(body, line)
	}
	flush()
	return root
}

func writeFixture(t *testing.T, root string, relative string, content string) {
	t.Helper()
	target := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(target), fixtureDirectory); err != nil {
		t.Fatalf("create the directory of %s: %v", relative, err)
	}
	if content != "" {
		content += "\n"
	}
	if err := os.WriteFile(target, []byte(content), fixtureFile); err != nil {
		t.Fatalf("write %s: %v", relative, err)
	}
}

// expectations reads the detectors that must and must not match a reference project.
func expectations(t *testing.T, name string) ([]string, []string) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read the expectations %s: %v", name, err)
	}
	present, absent := []string{}, []string{}
	for _, token := range strings.Fields(string(content)) {
		if strings.HasPrefix(token, "+") {
			present = append(present, token[1:])
			continue
		}
		absent = append(absent, strings.TrimPrefix(token, "-"))
	}
	return present, absent
}

// engineFor builds an engine over a project directory and a home directory.
func engineFor(project string, home string, runner interfaces.ProcessRunner, variables definedVariables) *discovery.DetectorEngine {
	projectInspector := infrastructurediscovery.NewProjectInspector(project, infrastructurediscovery.NewGitDirectory(project, runner).Common)
	homeInspector := infrastructurediscovery.NewHomeInspector(home)
	inspectors := map[entities.DiscoveryScope]interfaces.DiscoveryInspector{
		entities.DiscoveryScopeProject: projectInspector,
		entities.DiscoveryScopeMachine: homeInspector,
		entities.DiscoveryScopeHarness: homeInspector,
	}
	return discovery.NewDetectorEngine(runner, variables, inspectors, home)
}

func matchedIdentifiers(matches []entities.DiscoveryMatch) map[string]entities.DiscoveryMatch {
	matched := map[string]entities.DiscoveryMatch{}
	for _, match := range matches {
		matched[match.Detector.ID] = match
	}
	return matched
}
