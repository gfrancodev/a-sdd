package utilities_test

import (
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

func TestGlobMatches(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		path    string
		matches bool
	}{
		{"exact file", "README.md", "README.md", true},
		{"exact file is anchored at the end", "README.md", "README.md.bak", false},
		{"exact file is anchored at the start", "README.md", "docs/README.md", false},
		{"a dot is literal", "a.go", "axgo", false},
		{"one star matches inside a segment", "*.go", "main.go", true},
		{"one star matches the empty text", "*.go", ".go", true},
		{"one star does not cross a directory", "*.go", "cmd/main.go", false},
		{"a question mark matches one character", "file?.txt", "file1.txt", true},
		{"a question mark needs a character", "file?.txt", "file.txt", false},
		{"a question mark does not match a separator", "a?b", "a/b", false},
		{"two stars match any depth", "src/**", "src/a/b/c.go", true},
		{"two stars match a direct child", "src/**", "src/a.go", true},
		{"two stars after a directory need the separator", "src/**", "src", false},
		{"two stars do not leak into a sibling", "src/**", "srcs/a.go", false},
		{"leading two stars match the root", "**/.env", ".env", true},
		{"leading two stars match any depth", "**/.env", "a/b/.env", true},
		{"leading two stars keep the name whole", "**/.env", "a/x.env", false},
		{"two stars in the middle match zero directories", "a/**/z", "a/z", true},
		{"two stars in the middle match many directories", "a/**/z", "a/b/c/z", true},
		{"two stars in the middle keep the segments whole", "a/**/z", "a/bz", false},
		{"two stars alone match everything", "**", "anything/at/all", true},
		{"two stars alone match the empty path", "**", "", true},
		{"a brace alternative", "**/.sdd/{state,evidence}/**", ".sdd/state/asdd.db", true},
		{"the other brace alternative", "**/.sdd/{state,evidence}/**", "x/.sdd/evidence/run.log", true},
		{"outside the brace alternatives", "**/.sdd/{state,evidence}/**", ".sdd/demands/a.xml", false},
		{"two brace groups", "{a,b}/{x,y}.go", "b/x.go", true},
		{"two brace groups refuse a mix outside", "{a,b}/{x,y}.go", "c/x.go", false},
		{"an empty brace alternative", "file{,.bak}", "file", true},
		{"an empty brace alternative, other branch", "file{,.bak}", "file.bak", true},
		{"regular expression characters are literal", "a+(b)[c]^$|.go", "a+(b)[c]^$|.go", true},
		{"a plus is not a repetition", "a+", "aa", false},
		{"brackets are not a class", "[ab].go", "a.go", false},
		{"the empty pattern matches only the empty path", "", "", true},
		{"the empty pattern refuses a path", "", "a", false},
		{"matching is case sensitive", "**/.env", ".ENV", false},
		{"two stars cross a new line in a directory name", "**/.env", "odd\nname/.env", true},
	}
	glob := utilities.Glob{}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if glob.Matches(item.pattern, item.path) != item.matches {
				t.Fatalf("Matches(%q, %q) expected %v", item.pattern, item.path, item.matches)
			}
		})
	}
}

func TestGlobExpand(t *testing.T) {
	glob := utilities.Glob{}
	cases := []struct {
		pattern  string
		expected []string
	}{
		{"plain", []string{"plain"}},
		{"{a,b}", []string{"a", "b"}},
		{"x{a,b}y{1,2}", []string{"xay1", "xay2", "xby1", "xby2"}},
		{"{a}", []string{"a"}},
		{"{}", []string{""}},
		{"{a,{b,c}}", []string{"a", "b", "c"}},
		{"unbalanced{a,b", []string{"unbalanced{a,b"}},
		{"unbalanced}a", []string{"unbalanced}a"}},
	}
	for _, item := range cases {
		t.Run(item.pattern, func(t *testing.T) {
			expanded := distinct(glob.Expand(item.pattern))
			if strings.Join(expanded, "|") != strings.Join(item.expected, "|") {
				t.Fatalf("Expand(%q) = %v, expected %v", item.pattern, expanded, item.expected)
			}
		})
	}
}

func distinct(values []string) []string {
	seen := map[string]bool{}
	unique := []string{}
	for _, value := range values {
		if !seen[value] {
			unique = append(unique, value)
		}
		seen[value] = true
	}
	sort.Strings(unique)
	return unique
}

func TestGlobStaticPrefix(t *testing.T) {
	glob := utilities.Glob{}
	cases := map[string]string{
		"src/a/**":       "src/a",
		"src/a/x.go":     "src/a",
		"src/*/model/**": "src",
		"README.md":      ".",
		"*.go":           ".",
		"**/*.go":        ".",
		"":               ".",
		"src/a?/x":       "src",
	}
	for pattern, expected := range cases {
		if prefix := glob.StaticPrefix(pattern); prefix != expected {
			t.Errorf("StaticPrefix(%q) = %q, expected %q", pattern, prefix, expected)
		}
	}
}

func TestGlobCompile(t *testing.T) {
	expression, err := utilities.Glob{}.Compile("src/**/*.go")
	if err != nil || !expression.MatchString("src/a/b.go") || expression.MatchString("lib/a/b.go") {
		t.Fatalf("Compile gave %v, %v", expression, err)
	}
}

func FuzzGlobMatches(f *testing.F) {
	f.Add("src/**/*.go", "src/a/b.go")
	f.Add("**/.sdd/{state,evidence}/**", ".sdd/state/asdd.db")
	f.Add("{a,{b,c}}", "b")
	f.Add("{{{{{{{{{{", "}}}}")
	f.Add("a?b*c", "a/b/c")
	f.Fuzz(func(t *testing.T, pattern string, path string) {
		if len(pattern) > 256 || strings.Count(pattern, "{") > 6 || !utf8.ValidString(pattern) {
			t.Skip()
		}
		glob := utilities.Glob{}
		matched := glob.Matches(pattern, path)
		if !strings.ContainsAny(pattern, "*?{}") && matched != (pattern == path) {
			t.Fatalf("a pattern without wildcard matches only itself: Matches(%q, %q) = %v", pattern, path, matched)
		}
		if !strings.ContainsAny(pattern, "{}") && !strings.Contains(pattern, "**") && matched && strings.Count(pattern, "/") != strings.Count(path, "/") {
			t.Fatalf("without two stars the depth is fixed: Matches(%q, %q)", pattern, path)
		}
		if !glob.Matches("**", path) {
			t.Fatalf("two stars must match %q", path)
		}
		if prefix := glob.StaticPrefix(pattern); strings.ContainsAny(prefix, "*?") {
			t.Fatalf("StaticPrefix(%q) = %q carries a wildcard", pattern, prefix)
		}
	})
}
