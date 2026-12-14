package resources

import (
	"bytes"
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"go.yaml.in/yaml/v4"
)

var frontmatterFence = []byte("---")

// YAMLFrontmatterReader splits skill and agent files into their YAML header and XML body.
type YAMLFrontmatterReader struct{}

// NewYAMLFrontmatterReader creates the reader.
func NewYAMLFrontmatterReader() *YAMLFrontmatterReader { return &YAMLFrontmatterReader{} }

// Read returns the header and the XML body with the line offset of the body inside the file.
func (r *YAMLFrontmatterReader) Read(_ context.Context, label string, content []byte) (entities.Frontmatter, entities.DocumentSource, error) {
	lines := bytes.Split(content, []byte("\n"))
	if len(lines) == 0 || !bytes.Equal(bytes.TrimSpace(lines[0]), frontmatterFence) {
		return entities.Frontmatter{}, entities.DocumentSource{}, domainerrors.New(domainerrors.FrontmatterInvalid, label+": the file must start with a YAML frontmatter block")
	}
	closing := closingFence(lines)
	if closing < 0 {
		return entities.Frontmatter{}, entities.DocumentSource{}, domainerrors.New(domainerrors.FrontmatterInvalid, label+": the frontmatter block is not closed")
	}
	header := map[string]yaml.Node{}
	if err := yaml.Unmarshal(bytes.Join(lines[1:closing], []byte("\n")), &header); err != nil {
		return entities.Frontmatter{}, entities.DocumentSource{}, domainerrors.Wrap(domainerrors.FrontmatterInvalid, err, label+": "+err.Error())
	}
	frontmatter := entities.Frontmatter{Name: scalar(header, "name"), Description: scalar(header, "description"), Keys: keys(header)}
	body := entities.DocumentSource{Label: label, Content: bytes.Join(lines[closing+1:], []byte("\n")), LineOffset: closing + 1}
	return frontmatter, body, nil
}

func closingFence(lines [][]byte) int {
	for index := 1; index < len(lines); index++ {
		if bytes.Equal(bytes.TrimSpace(lines[index]), frontmatterFence) {
			return index
		}
	}
	return -1
}

func scalar(header map[string]yaml.Node, key string) string {
	node, found := header[key]
	if !found {
		return ""
	}
	return string(bytes.TrimSpace([]byte(node.Value)))
}

func keys(header map[string]yaml.Node) []string {
	names := make([]string, 0, len(header))
	for name := range header {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
