package policies

import (
	"regexp"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	// IndexPath is the path of the index file from the plugin root.
	IndexPath = "index.xml"
	// IndexCollection is the collection that holds the index file.
	IndexCollection = "plugin.index"
	// IndexSourcesCollection is the collection that lists every source file of the plugin.
	IndexSourcesCollection = "plugin.sources"

	indexIdentifierSeparator = "."
	indexPathSeparator       = "/"
	indexPublicVisibility    = "public"
)

type indexIdentifierRule struct {
	pattern  *regexp.Regexp
	template string
}

// indexIdentifierRules derive the stable identifier of a resource from its path. The first
// rule that matches wins. They reproduce the references the documents already use, such as
// protocol.constitution, registry.skills, policy.recovery and orchestrator.behavior.
var indexIdentifierRules = []indexIdentifierRule{
	{pattern: regexp.MustCompile(`^skills/([^/]+)/SKILL\.md$`), template: "skill.$1"},
	{pattern: regexp.MustCompile(`^agents/([^/]+)/AGENT\.md$`), template: "agent.$1"},
	{pattern: regexp.MustCompile(`^(?:skills|agents)/([^/]+)/([^/]+)\.xml$`), template: "$1.$2"},
	{pattern: regexp.MustCompile(`^protocol/workflows/([^/]+)\.xml$`), template: "workflow.$1"},
	{pattern: regexp.MustCompile(`^protocol/state-machines/([^/]+)\.xml$`), template: "state-machine.$1"},
	{pattern: regexp.MustCompile(`^protocol/contracts/([^/]+)\.xml$`), template: "contract.$1"},
	{pattern: regexp.MustCompile(`^policies/([^/]+)\.xml$`), template: "policy.$1"},
	{pattern: regexp.MustCompile(`^registries/([^/]+)\.xml$`), template: "registry.$1"},
	{pattern: regexp.MustCompile(`^schemas/xml/([^/]+)\.xsd$`), template: "schema.$1"},
}

var indexExtension = regexp.MustCompile(`\.[A-Za-z0-9]+$`)

// indexMandatoryPaths are the resources read at activation. Everything else is read on demand.
var indexMandatoryPaths = map[string]bool{
	"protocol/constitution.xml": true,
}

// indexedFormats are the formats that carry a document the index can describe.
var indexedFormats = map[string]bool{
	FormatXML:         true,
	FormatMarkdownXML: true,
	FormatSchema:      true,
}

// IndexLayout knows how a source file of the plugin becomes a resource of the index.
type IndexLayout struct{}

// Indexed reports whether a file of the given format is listed in the index. The index file
// itself is never listed.
func (IndexLayout) Indexed(path string, format string) bool {
	return path != IndexPath && indexedFormats[format]
}

// Identifier returns the stable identifier of the resource at a path.
func (IndexLayout) Identifier(path string) string {
	for _, rule := range indexIdentifierRules {
		if rule.pattern.MatchString(path) {
			return rule.pattern.ReplaceAllString(path, rule.template)
		}
	}
	return strings.ReplaceAll(indexExtension.ReplaceAllString(path, ""), indexPathSeparator, indexIdentifierSeparator)
}

// Loading tells whether a resource is read at activation or on demand. The public skill is
// the entry point, so it is mandatory like the paths the layout lists.
func (IndexLayout) Loading(path string, skill entities.KnowledgeSkill) string {
	if indexMandatoryPaths[path] || skill.Visibility == indexPublicVisibility {
		return entities.IndexLoadingMandatory
	}
	return entities.IndexLoadingOnDemand
}
