package cli

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/knowledge"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	knowledgeFlagCategory   = "category"
	knowledgeFlagSection    = "section"
	knowledgeFlagExpression = "xpath"
	knowledgeFlagDemand     = "demand"
	knowledgeFlagTask       = "task"
	knowledgeFlagLimit      = "limit"
	knowledgeFlagScope      = "scope"
	knowledgeFlagWrite      = "write"
	knowledgeFlagCheck      = "check"
)

func init() { commandRegistrations = append(commandRegistrations, registerKnowledgeCommands) }

func registerKnowledgeCommands(root *cobra.Command, current *session) {
	knowledgeSkillCommands(root, current)
	knowledgeResourceCommands(root, current)
	knowledgeIndexCommands(root, current)
}

func knowledgeSkillCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "skill", "List the skills and read one by section")
	category := ""
	list := &cobra.Command{
		Use: "list", Short: "List the skills with what each one is for", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			skills, err := current.container.Knowledge().ListSkills.Execute(command.Context(), knowledge.ListSkillsInput{Category: category})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.KnowledgeSkillListMapper{}.ToResponse(category, skills))
		},
	}
	list.Flags().StringVar(&category, knowledgeFlagCategory, "", "list only the skills of this category")
	sections := []string{}
	show := &cobra.Command{
		Use: "show <skill>", Short: "Show the summary of a skill, or only the sections asked", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			view, err := current.container.Knowledge().ShowSkill.Execute(command.Context(), knowledge.ShowSkillInput{ID: arguments[0], Sections: sections})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.KnowledgeSkillViewMapper{}.ToResponse(view))
		},
	}
	show.Flags().StringArrayVar(&sections, knowledgeFlagSection, nil, "section to return, repeatable: summary, all or the name of a section such as rules")
	commands.AddCommand(list, show)
}

func knowledgeResourceCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "resource", "Read a document or a record of the semantic base by reference")
	input := knowledge.ShowResourceInput{}
	show := &cobra.Command{
		Use:   "show <reference>",
		Short: "Show a collection, an index identifier, a plugin path or TYPE:ID such as gate:task.verification",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			request := input
			request.Reference = arguments[0]
			view, err := current.container.Knowledge().ShowResource.Execute(command.Context(), request)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.KnowledgeResourceMapper{}.ToResponse(view))
		},
	}
	show.Flags().StringVar(&input.Expression, knowledgeFlagExpression, "", "XPath 3.1 expression that selects the fragment wanted, read only")
	show.Flags().StringVar(&input.Demand, knowledgeFlagDemand, "", "demand a demand document is read for, defaults to the active one")
	show.Flags().StringVar(&input.Task, knowledgeFlagTask, "", "task a task document is read for")
	show.Flags().IntVar(&input.Limit, knowledgeFlagLimit, 0, "most items to return, never more than the limit of the query policy")
	commands.AddCommand(show)
}

func knowledgeIndexCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "index", "Build and search the index of the plugin and of the project")
	write, check := false, false
	build := &cobra.Command{
		Use:   "build",
		Short: "Index the plugin and the project; with --write, store index.xml in the plugin root; with --check, fail when it drifted",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return knowledgeIndexBuild(command, current, write, check)
		},
	}
	build.Flags().BoolVar(&write, knowledgeFlagWrite, false, "write index.xml into the directory given with --plugin-root")
	build.Flags().BoolVar(&check, knowledgeFlagCheck, false, "compare the committed index.xml with the generated one and fail when they differ")
	input := knowledge.SearchIndexInput{}
	search := &cobra.Command{
		Use: "search <terms>...", Short: "Search documents and records by text, best match first", Args: cobra.MinimumNArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			request := input
			request.Terms = strings.Join(arguments, " ")
			found, err := current.container.Knowledge().SearchIndex.Execute(command.Context(), request)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.KnowledgeSearchMapper{}.ToResponse(found))
		},
	}
	search.Flags().StringVar(&input.Scope, knowledgeFlagScope, "", "search only the plugin or only the project")
	search.Flags().IntVar(&input.Limit, knowledgeFlagLimit, 0, "most matches to return")
	commands.AddCommand(build, search)
}

// knowledgeIndexBuild reports the index, writes the index file or checks it against the sources.
func knowledgeIndexBuild(command *cobra.Command, current *session, write bool, check bool) error {
	if write && check {
		return domainerrors.New(domainerrors.ArgumentInvalid, "--write and --check do not go together")
	}
	if check {
		drift, err := current.container.Knowledge().CheckIndex.Execute(command.Context())
		if err != nil {
			return err
		}
		if err := current.printer.Print(responses.KnowledgeDriftMapper{}.ToResponse(drift)); err != nil {
			return err
		}
		return refusal(!drift.Clean(), domainerrors.IndexStale, knowledge.DriftDetail(drift))
	}
	if write {
		summary, err := current.container.Knowledge().WriteIndex.Execute(command.Context())
		if err != nil {
			return err
		}
		return current.printer.Print(responses.KnowledgeIndexMapper{}.ToResponse(summary))
	}
	summary, err := current.container.Knowledge().BuildIndex.Execute(command.Context())
	if err != nil {
		return err
	}
	return current.printer.Print(responses.KnowledgeIndexMapper{}.ToResponse(summary))
}
