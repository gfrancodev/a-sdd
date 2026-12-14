// Package asdd embeds the plugin sources so the runtime works without a checkout.
package asdd

import "embed"

// Assets holds the plugin sources. Each directory has its own line so a new directory is
// one added line. The evaluation fixtures carry the hidden project state of each scenario,
// so that directory is embedded with its dot files. The studio is embedded without its mock,
// which only serves the development of the interface.
//
//go:embed VERSION
//go:embed LICENSE
//go:embed adapters
//go:embed agents
//go:embed discovery
//go:embed all:evals
//go:embed gates
//go:embed glossary
//go:embed governance
//go:embed hooks
//go:embed index.xml
//go:embed policies
//go:embed protocol
//go:embed questionnaires
//go:embed registries
//go:embed schemas
//go:embed semantic
//go:embed skills
//go:embed studio/index.html studio/manifest.json
//go:embed studio/assets studio/components studio/core studio/exports
//go:embed studio/renderers studio/styles studio/views
//go:embed templates
var Assets embed.FS
