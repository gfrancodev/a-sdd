package policies

// Values of the plugin that are not decided yet. They live here and nowhere else, and
// reach every generated file as the template variables plugin.module, plugin.license and
// plugin.repository. Replace the placeholders in this file once the decision is made.
const (
	// AdapterModulePath is the Go module of the runtime. UNDECIDED: it mirrors go.mod.
	AdapterModulePath = "github.com/gfrancodev/a-sdd"
	// AdapterLicense is the license of the plugin. UNDECIDED: placeholder, not a real license.
	AdapterLicense = "LicenseRef-UNDECIDED"
	// AdapterRepositoryURL is the public repository. UNDECIDED: placeholder on a reserved domain.
	AdapterRepositoryURL = "https://example.invalid/UNDECIDED/a-sdd"
)

// Identity of the plugin inside every harness.
const (
	AdapterPluginName        = "a-sdd"
	AdapterPluginDisplayName = "A-SDD"
	AdapterPluginAuthor      = "A-SDD contributors"
	AdapterPluginKeywords    = "spec-driven-development,governance,agents"
	AdapterRuntimeCommand    = "asdd"
	AdapterServerName        = "asdd"
	AdapterHookScript        = "hooks/scripts/asdd-hook"
	AdapterPublicSkill       = "skills/a-sdd/SKILL.md"
	AdapterCentralAgent      = "agents/orchestrator/AGENT.md"
	AdapterVersionFile       = "VERSION"
)
