package adapter

import (
	"context"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	// TargetAll selects every harness.
	TargetAll = "all"

	sourcesCollection = "plugin.sources"
	everythingBelow   = "/**/*"
)

type stepBuilder func(ctx context.Context, step entities.AdapterStep, values entities.AdapterTemplateContext) ([]entities.AdapterFile, error)

// PackageAssembler builds the files one harness loads from the single plugin source:
// it renders the templates of the adapter, copies the public skill and the hook scripts,
// and adds the plugin sources as the library.
type PackageAssembler struct {
	adapters    interfaces.AdapterRepository
	resources   interfaces.ResourceStore
	renderer    interfaces.AdapterTemplateRenderer
	frontmatter interfaces.FrontmatterReader
	collections interfaces.CollectionRepository
	builders    map[string]stepBuilder
}

// NewPackageAssembler creates the assembler.
func NewPackageAssembler(adapters interfaces.AdapterRepository, resources interfaces.ResourceStore, renderer interfaces.AdapterTemplateRenderer, frontmatter interfaces.FrontmatterReader, collections interfaces.CollectionRepository) *PackageAssembler {
	assembler := &PackageAssembler{adapters: adapters, resources: resources, renderer: renderer, frontmatter: frontmatter, collections: collections}
	assembler.builders = map[string]stepBuilder{
		entities.AdapterStepRender:  assembler.render,
		entities.AdapterStepCopy:    assembler.copy,
		entities.AdapterStepLibrary: assembler.library,
	}
	return assembler
}

// Select returns the adapter of one harness, or every adapter for the target all.
func (a *PackageAssembler) Select(ctx context.Context, target string) ([]entities.Adapter, error) {
	if target == TargetAll {
		return a.adapters.List(ctx)
	}
	adapter, err := a.adapters.Load(ctx, target)
	if err != nil {
		return nil, err
	}
	return []entities.Adapter{adapter}, nil
}

// Assemble returns the files of the package of one harness, ordered by path.
func (a *PackageAssembler) Assemble(ctx context.Context, adapter entities.Adapter) (entities.AdapterPackage, error) {
	values, err := a.describe(ctx, adapter)
	if err != nil {
		return entities.AdapterPackage{}, err
	}
	files := map[string]entities.AdapterFile{}
	for _, step := range adapter.Steps {
		built, err := a.build(ctx, step, values)
		if err != nil {
			return entities.AdapterPackage{}, err
		}
		if err := collect(files, built, adapter.Harness); err != nil {
			return entities.AdapterPackage{}, err
		}
	}
	return entities.AdapterPackage{Adapter: adapter, Files: ordered(files)}, nil
}

// Version returns the version of the plugin.
func (a *PackageAssembler) Version(ctx context.Context) (string, error) {
	content, err := a.resources.Read(ctx, policies.AdapterVersionFile)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(content)), nil
}

func (a *PackageAssembler) build(ctx context.Context, step entities.AdapterStep, values entities.AdapterTemplateContext) ([]entities.AdapterFile, error) {
	builder, known := a.builders[step.Kind]
	if !known {
		return nil, domainerrors.New(domainerrors.AdapterInvalid, "unknown distribution step "+step.Kind)
	}
	return builder(ctx, step, values)
}

func (a *PackageAssembler) render(ctx context.Context, step entities.AdapterStep, values entities.AdapterTemplateContext) ([]entities.AdapterFile, error) {
	content, err := a.renderer.Render(ctx, step.Source, values)
	if err != nil {
		return nil, err
	}
	return []entities.AdapterFile{{Path: step.Target, Content: content, Executable: step.Executable, Repository: step.Repository}}, nil
}

// copy places one file, or every file below a directory, under the target.
func (a *PackageAssembler) copy(ctx context.Context, step entities.AdapterStep, _ entities.AdapterTemplateContext) ([]entities.AdapterFile, error) {
	below, err := a.resources.List(ctx, step.Source+everythingBelow)
	if err != nil {
		return nil, err
	}
	if len(below) == 0 {
		return a.place(ctx, []string{step.Source}, path.Dir(step.Source), path.Dir(step.Target), step.Executable)
	}
	return a.place(ctx, below, step.Source, step.Target, step.Executable)
}

// library places the plugin sources under the target, with the same layout as the repository.
func (a *PackageAssembler) library(ctx context.Context, step entities.AdapterStep, _ entities.AdapterTemplateContext) ([]entities.AdapterFile, error) {
	collections, err := a.collections.Load(ctx)
	if err != nil {
		return nil, err
	}
	sources, found := collections.Find(sourcesCollection)
	if !found {
		return nil, domainerrors.New(domainerrors.AdapterInvalid, "the collection "+sourcesCollection+" is not declared")
	}
	listed, err := a.resources.List(ctx, sources.Pattern)
	if err != nil {
		return nil, err
	}
	return a.place(ctx, append(listed, policies.AdapterVersionFile), ".", step.Target, false)
}

func (a *PackageAssembler) place(ctx context.Context, sources []string, from string, to string, executable bool) ([]entities.AdapterFile, error) {
	files := make([]entities.AdapterFile, 0, len(sources))
	for _, source := range sources {
		content, err := a.resources.Read(ctx, source)
		if err != nil {
			return nil, err
		}
		relative := strings.TrimPrefix(strings.TrimPrefix(source, from), "/")
		files = append(files, entities.AdapterFile{Path: path.Join(to, relative), Content: content, Executable: executable})
	}
	return files, nil
}

func (a *PackageAssembler) describe(ctx context.Context, adapter entities.Adapter) (entities.AdapterTemplateContext, error) {
	version, err := a.Version(ctx)
	if err != nil {
		return entities.AdapterTemplateContext{}, err
	}
	skill, _, err := a.header(ctx, policies.AdapterPublicSkill)
	if err != nil {
		return entities.AdapterTemplateContext{}, err
	}
	agent, body, err := a.header(ctx, policies.AdapterCentralAgent)
	if err != nil {
		return entities.AdapterTemplateContext{}, err
	}
	return entities.AdapterTemplateContext{
		Plugin: map[string]string{
			"name": policies.AdapterPluginName, "display_name": policies.AdapterPluginDisplayName, "version": version,
			"description": skill.Description, "author": policies.AdapterPluginAuthor, "keywords": policies.AdapterPluginKeywords,
			"license": policies.AdapterLicense, "repository": policies.AdapterRepositoryURL, "module": policies.AdapterModulePath,
		},
		Runtime: map[string]string{"command": policies.AdapterRuntimeCommand, "server": policies.AdapterServerName, "script": policies.AdapterHookScript},
		Skill:   map[string]string{"name": skill.Name, "description": skill.Description},
		Agent:   map[string]string{"name": agent.Name, "description": agent.Description, "body": strings.TrimSpace(body)},
		Harness: map[string]string{"id": adapter.Harness, "name": adapter.Name, "level": adapter.Level, "protocol": adapter.Protocol},
		Events:  eventValues(adapter.Events),
	}, nil
}

func (a *PackageAssembler) header(ctx context.Context, source string) (entities.Frontmatter, string, error) {
	content, err := a.resources.Read(ctx, source)
	if err != nil {
		return entities.Frontmatter{}, "", err
	}
	frontmatter, body, err := a.frontmatter.Read(ctx, source, content)
	return frontmatter, string(body.Content), err
}

func eventValues(events []entities.AdapterEvent) []map[string]string {
	values := make([]map[string]string, 0, len(events))
	for _, event := range events {
		values = append(values, map[string]string{"native": event.Native, "canonical": event.Canonical, "blocking": strconv.FormatBool(event.Blocking)})
	}
	return values
}

func collect(files map[string]entities.AdapterFile, built []entities.AdapterFile, harness string) error {
	for _, file := range built {
		if _, taken := files[file.Path]; taken {
			return domainerrors.New(domainerrors.AdapterInvalid, harness+": two distribution steps write "+file.Path)
		}
		files[file.Path] = file
	}
	return nil
}

func ordered(files map[string]entities.AdapterFile) []entities.AdapterFile {
	list := make([]entities.AdapterFile, 0, len(files))
	for _, file := range files {
		list = append(list, file)
	}
	sort.Slice(list, func(left int, right int) bool { return list[left].Path < list[right].Path })
	return list
}
