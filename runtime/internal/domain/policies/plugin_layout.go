// Package policies holds pure domain rules.
package policies

import "strings"

const (
	FormatXML         = "xml"
	FormatMarkdownXML = "markdown-xml"
	FormatSchema      = "schema"
	FormatAssertions  = "assertions"
	FormatTemplate    = "template"
	FormatOther       = "other"
)

type formatRule struct {
	suffix string
	format string
}

var formatRules = []formatRule{
	{suffix: ".jinja", format: FormatTemplate},
	{suffix: "/SKILL.md", format: FormatMarkdownXML},
	{suffix: "/AGENT.md", format: FormatMarkdownXML},
	{suffix: ".xsd", format: FormatSchema},
	{suffix: ".sch", format: FormatAssertions},
	{suffix: ".xml", format: FormatXML},
}

// PluginLayout knows how each file of the plugin sources must be read.
type PluginLayout struct{}

// Format returns the format of a plugin file from its path.
func (PluginLayout) Format(path string) string {
	for _, rule := range formatRules {
		if strings.HasSuffix(path, rule.suffix) {
			return rule.format
		}
	}
	return FormatOther
}

// IsDocument reports whether the format carries an A-SDD document.
func (PluginLayout) IsDocument(format string) bool {
	return format == FormatXML || format == FormatMarkdownXML
}
