package policies

// Values the owner decided (DEC-009). They live here and nowhere else, and reach every generated
// file as the template variables plugin.module, plugin.license and plugin.repository.
const (
	// AdapterModulePath is the Go module of the runtime; it mirrors go.mod.
	AdapterModulePath = "github.com/gfrancodev/a-sdd"
	// AdapterLicense is the SPDX identifier of the license in LICENSE.
	AdapterLicense = "MIT"
	// AdapterRepositoryURL is the public repository, the one the installers download from.
	AdapterRepositoryURL = "https://github.com/gfrancodev/a-sdd"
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
