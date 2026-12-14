package discovery_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// TestDetectorEngineAgreesWithTheReferenceProjects evaluates every detector of the plugin
// against the three reference projects of the detector author and checks each recorded
// expectation: the detectors that must match and the ones that must not.
func TestDetectorEngineAgreesWithTheReferenceProjects(t *testing.T) {
	detectors, err := pluginCatalog(t).Detectors(context.Background())
	if err != nil {
		t.Fatalf("load the detectors: %v", err)
	}
	known := map[string]bool{}
	for _, detector := range detectors {
		known[detector.ID] = true
	}
	checked := 0
	for _, name := range []string{"node", "python", "polyglot"} {
		t.Run(name, func(t *testing.T) {
			project := materialize(t, name+".txtar")
			engine := engineFor(project, t.TempDir(), newScriptedRunner(referenceExecutables, map[string]string{}), definedVariables{}).WithoutVersions()
			matched := matchedIdentifiers(engine.Evaluate(context.Background(), detectors, policies.SecretFirewall{}))
			present, absent := expectations(t, name+".expected")
			for _, id := range present {
				checked++
				if !known[id] {
					t.Errorf("the expectations name the unknown detector %s", id)
				}
				if _, found := matched[id]; !found {
					t.Errorf("the detector %s must match the %s project", id, name)
				}
			}
			for _, id := range absent {
				checked++
				if !known[id] {
					t.Errorf("the expectations name the unknown detector %s", id)
				}
				if _, found := matched[id]; found {
					t.Errorf("the detector %s must not match the %s project", id, name)
				}
			}
		})
	}
	if checked != 243 {
		t.Fatalf("checked %d expectations, the reference holds 243", checked)
	}
}

func TestDetectorEngineMatchers(t *testing.T) {
	project, home := t.TempDir(), t.TempDir()
	writeFixture(t, project, "package.json", `{"name":"demo","scripts":{"test":"vitest run","lint":"echo \"no lint\"","a/b":"slash","c~d":"tilde"},"workspaces":["apps/*","packages/*"],"private":true,"nothing":null}`)
	writeFixture(t, project, "broken.json", `{"scripts":`)
	writeFixture(t, project, "Makefile", "build:\n\tgo build ./...\n\ntest:\n\tgo test ./...")
	writeFixture(t, project, "src/deep/tree/SKILL.md", "# skill")
	writeFixture(t, project, ".hidden/rules/first.md", "rule")
	writeFixture(t, home, ".tool/config.toml", "mode = \"strict\"")
	engine := engineFor(project, home, newScriptedRunner([]string{"go"}, map[string]string{"go": "go version go1.26.1 linux/amd64\n"}), definedVariables{"CI": true})

	cases := []struct {
		name    string
		scope   entities.DiscoveryScope
		mode    string
		matcher []entities.DiscoveryMatcher
		matches bool
	}{
		{name: "file that exists", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: "Makefile"}}, matches: true},
		{name: "file that is a directory", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: "src"}}, matches: false},
		{name: "directory that exists", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "directory", Path: "src/deep"}}, matches: true},
		{name: "directory that is a file", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "directory", Path: "Makefile"}}, matches: false},
		{name: "glob across directories", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "glob", Pattern: "src/**/SKILL.md"}}, matches: true},
		{name: "glob with zero directories", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "glob", Pattern: "src/deep/tree/**/SKILL.md"}}, matches: true},
		{name: "glob inside a dot directory", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "glob", Pattern: ".hidden/rules/*.{md,mdc}"}}, matches: true},
		{name: "glob that only finds a directory", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "glob", Pattern: "src/*"}}, matches: false},
		{name: "json value that exists", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/private"}}, matches: true},
		{name: "json null that exists", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/nothing"}}, matches: true},
		{name: "json value that is missing", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/scripts/build"}}, matches: false},
		{name: "json text that matches", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/scripts/test", Pattern: "vitest"}}, matches: true},
		{name: "json text that is excluded", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/scripts/lint", Pattern: ".+", NotPattern: "no lint"}}, matches: false},
		{name: "json pattern on a value that is not text", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/private", Pattern: "true"}}, matches: false},
		{name: "json list index", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/workspaces/1", Pattern: "^packages"}}, matches: true},
		{name: "json list index out of range", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/workspaces/2"}}, matches: false},
		{name: "json pointer with an escaped slash", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/scripts/a~1b", Pattern: "^slash$"}}, matches: true},
		{name: "json pointer with an escaped tilde", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "package.json", Pointer: "/scripts/c~0d", Pattern: "^tilde$"}}, matches: true},
		{name: "json document that does not parse", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "json-value", Path: "broken.json", Pointer: "/scripts"}}, matches: false},
		{name: "text that matches", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "text-match", Path: "Makefile", Pattern: `(?m)^test\s*:`}}, matches: true},
		{name: "text that does not match", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "text-match", Path: "Makefile", Pattern: `(?m)^lint\s*:`}}, matches: false},
		{name: "pattern that does not compile", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "text-match", Path: "Makefile", Pattern: `(`}}, matches: false},
		{name: "executable on the search path", scope: entities.DiscoveryScopeMachine, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "executable", Name: "go"}}, matches: true},
		{name: "executable that is missing", scope: entities.DiscoveryScopeMachine, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "executable", Name: "cargo"}}, matches: false},
		{name: "variable that is set", scope: entities.DiscoveryScopeMachine, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "environment-variable", Name: "CI"}}, matches: true},
		{name: "variable that is not set", scope: entities.DiscoveryScopeMachine, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "environment-variable", Name: "GITHUB_ACTIONS"}}, matches: false},
		{name: "home file of the harness scope", scope: entities.DiscoveryScopeHarness, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "text-match", Path: ".tool/config.toml", Pattern: `strict`}}, matches: true},
		{name: "home file is not a project file", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: ".tool/config.toml"}}, matches: false},
		{name: "absolute path is refused in a project", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: filepath.Join(home, ".tool/config.toml")}}, matches: false},
		{name: "absolute path is used as it is on the machine", scope: entities.DiscoveryScopeMachine, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: filepath.Join(project, "Makefile")}}, matches: true},
		{name: "all needs every matcher", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: "Makefile"}, {Kind: "file", Path: "missing"}}, matches: false},
		{name: "any needs one matcher", scope: entities.DiscoveryScopeProject, mode: "any", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: "missing"}, {Kind: "file", Path: "Makefile"}}, matches: true},
		{name: "any with no hit", scope: entities.DiscoveryScopeProject, mode: "any", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: "missing"}}, matches: false},
		{name: "unknown mode never matches", scope: entities.DiscoveryScopeProject, mode: "most", matcher: []entities.DiscoveryMatcher{{Kind: "file", Path: "Makefile"}}, matches: false},
		{name: "unknown matcher never holds", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{{Kind: "exit-code", Name: "true"}}, matches: false},
		{name: "detector without matchers", scope: entities.DiscoveryScopeProject, mode: "all", matcher: []entities.DiscoveryMatcher{}, matches: false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			detector := entities.DiscoveryDetector{ID: "probe", Scope: item.scope, Mode: item.mode, Matchers: item.matcher}
			matches := engine.Evaluate(context.Background(), []entities.DiscoveryDetector{detector}, policies.SecretFirewall{})
			if (len(matches) == 1) != item.matches {
				t.Fatalf("matched=%v, expected %v", len(matches) == 1, item.matches)
			}
		})
	}
}

func TestDetectorEngineRecordsEvidenceAndVersion(t *testing.T) {
	project, home := t.TempDir(), t.TempDir()
	writeFixture(t, project, "go.mod", "module example.com/demo\n\ngo 1.22")
	writeFixture(t, project, "package.json", `{"scripts":{"deploy":"deploy --token ghp_abcdefghijklmnopqrstuvwxyz0123456789"}}`)
	writeFixture(t, home, ".tool/settings.json", `{"enabled":true}`)
	runner := newScriptedRunner([]string{"go", "node"}, map[string]string{"go": "go version go1.26.1 linux/amd64\n", "node": "garbage"})
	engine := engineFor(project, home, runner, definedVariables{"CI": true})
	firewall, _ := policies.NewSecretFirewall([]entities.SecretPattern{{ID: "github-token", Kind: "token", Expression: `ghp_[A-Za-z0-9]{36}`}}, "[redacted]")
	detectors := []entities.DiscoveryDetector{
		{ID: "go", Scope: entities.DiscoveryScopeProject, Mode: "all", Matchers: []entities.DiscoveryMatcher{
			{Kind: "file", Path: "go.mod"},
			{Kind: "executable", Name: "node", VersionArgument: "--version", VersionPattern: `v(\d+\.\d+\.\d+)`},
			{Kind: "executable", Name: "go", VersionArgument: "version", VersionPattern: `go version go(\d+\.\d+(?:\.\d+)?)`},
		}},
		{ID: "go-again", Scope: entities.DiscoveryScopeProject, Mode: "all", Matchers: []entities.DiscoveryMatcher{
			{Kind: "executable", Name: "go", VersionArgument: "version", VersionPattern: `go version go(\d+\.\d+(?:\.\d+)?)`},
		}},
		{ID: "deploy", Scope: entities.DiscoveryScopeProject, Mode: "all", Matchers: []entities.DiscoveryMatcher{
			{Kind: "json-value", Path: "package.json", Pointer: "/scripts/deploy", Pattern: "deploy"},
			{Kind: "environment-variable", Name: "CI"},
		}},
		{ID: "home", Scope: entities.DiscoveryScopeHarness, Mode: "all", Matchers: []entities.DiscoveryMatcher{{Kind: "file", Path: ".tool/settings.json"}}},
	}
	matched := matchedIdentifiers(engine.Evaluate(context.Background(), detectors, firewall))
	if len(matched) != 4 {
		t.Fatalf("matched %d detectors, expected 4", len(matched))
	}
	if matched["go"].Version != "1.26.1" {
		t.Fatalf("the version comes from the first probe that reports one, got %q", matched["go"].Version)
	}
	last := matched["go"].Sources[len(matched["go"].Sources)-1]
	if last.Executable != "go" || !strings.Contains(last.Text, "version 1.26.1 reported by go version") {
		t.Fatalf("the version evidence names the command, got %+v", last)
	}
	if matched["go"].Sources[0].Path != "go.mod" {
		t.Fatalf("the first evidence is the first matcher, got %+v", matched["go"].Sources[0])
	}
	commands := 0
	for _, request := range runner.requests {
		commands++
		if request.Directory != home || request.Timeout <= 0 {
			t.Fatalf("a version command runs away from the project with a timeout, got %+v", request)
		}
		if !strings.Contains(strings.Join(request.Environment, " "), "GOTOOLCHAIN=local") {
			t.Fatalf("a version command must not download a toolchain, got %v", request.Environment)
		}
	}
	if commands != 2 {
		t.Fatalf("each version command runs once per process, ran %d", commands)
	}
	evidence := matched["deploy"].Sources[0].Text
	if strings.Contains(evidence, "ghp_") || !strings.Contains(evidence, "[redacted]") {
		t.Fatalf("a value read from a file passes the firewall, got %q", evidence)
	}
	if matched["deploy"].Sources[1].Text != "the environment variable CI is set" {
		t.Fatalf("a variable is reported by presence only, got %q", matched["deploy"].Sources[1].Text)
	}
	if matched["home"].Sources[0].Path != "~/.tool/settings.json" {
		t.Fatalf("a path of the home is shown under the home, got %q", matched["home"].Sources[0].Path)
	}
}

func TestDetectorEngineWithoutVersionsStartsNoProcess(t *testing.T) {
	runner := newScriptedRunner([]string{"go"}, map[string]string{"go": "go version go1.26.1"})
	engine := engineFor(t.TempDir(), t.TempDir(), runner, definedVariables{}).WithoutVersions()
	detector := entities.DiscoveryDetector{ID: "go", Scope: entities.DiscoveryScopeMachine, Mode: "all", Matchers: []entities.DiscoveryMatcher{{Kind: "executable", Name: "go", VersionArgument: "version", VersionPattern: `go(\d+\.\d+)`}}}
	matches := engine.Evaluate(context.Background(), []entities.DiscoveryDetector{detector}, policies.SecretFirewall{})
	if len(matches) != 1 || matches[0].Version != "" || len(runner.requests) != 0 {
		t.Fatalf("the executable matches and no process starts, got %+v with %d requests", matches, len(runner.requests))
	}
}

func TestDetectorEngineStopsWhenTheContextEnds(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module demo\n"), fixtureFile); err != nil {
		t.Fatal(err)
	}
	engine := engineFor(project, t.TempDir(), newScriptedRunner(nil, nil), definedVariables{})
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	detector := entities.DiscoveryDetector{ID: "go", Scope: entities.DiscoveryScopeProject, Mode: "all", Matchers: []entities.DiscoveryMatcher{{Kind: "file", Path: "go.mod"}}}
	if matches := engine.Evaluate(ended, []entities.DiscoveryDetector{detector}, policies.SecretFirewall{}); len(matches) != 0 {
		t.Fatalf("an ended context evaluates nothing, got %d matches", len(matches))
	}
}
