package policies

import (
	"regexp"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

const (
	CommitConventionConventional = "conventional"
	CommitConventionGitmoji      = "gitmoji-conventional"
	CommitConventionFree         = "free"

	maximumSlugLength       = 50
	slugSeparator           = "-"
	defaultBranchKind       = "feature"
	defaultCommitKind       = "chore"
	branchKindPlaceholder   = "{type}"
	branchDemandPlaceholder = "{demand}"
	branchSlugPlaceholder   = "{slug}"
	branchWordExpression    = "[a-z0-9]+"
	branchPhraseExpression  = "[a-z0-9][a-z0-9._-]*"
	commitCommentPrefix     = "#"
	commitReferenceTrailer  = "Refs: "
)

// branchKinds maps the type of a demand to the prefix of its branch.
var branchKinds = map[string]string{
	"feature-development": "feature", "bug-fix": "fix", "refactoring": "refactor", "documentation": "docs", "testing": "test",
	"security-remediation": "security", "architecture-change": "architecture", "delivery": "chore",
}

// commitKinds maps the type of a demand to the type of a conventional commit.
var commitKinds = map[string]string{
	"feature-development": "feat", "bug-fix": "fix", "refactoring": "refactor", "documentation": "docs", "testing": "test",
	"security-remediation": "fix", "performance": "perf",
}

// commitGitmoji maps the type of a conventional commit to the gitmoji code that leads it.
var commitGitmoji = map[string]string{
	"feat": ":sparkles:", "fix": ":bug:", "refactor": ":recycle:", "docs": ":memo:", "test": ":white_check_mark:", "perf": ":zap:", "chore": ":wrench:",
}

var (
	slugForbidden        = regexp.MustCompile(`[^a-z0-9]+`)
	conventionalSubject  = regexp.MustCompile(`^(build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test)(\([^()\s]+\))?!?: \S.*$`)
	gitmojiPrefix        = regexp.MustCompile(`^(?::[a-z0-9_+-]+:|[^\x00-\x7F]\S*)\s+`)
	generatedSubject     = regexp.MustCompile(`^(Merge |Revert ")`)
	harnessTrailer       = regexp.MustCompile(`(?i)^\s*(co-authored-by:.*(claude|anthropic|codex|openai|copilot|cursor|gemini|aider|devin|opencode|windsurf|cline)|.*generated (with|by) .*(claude|codex|copilot|cursor|gemini|aider|opencode))`)
	pipelineSkipMarker   = regexp.MustCompile(`(?i)\[(skip ci|ci skip|no ci|skip actions|actions skip|skip checks)\]`)
	conventionViolations = map[string]func(subject string) string{
		CommitConventionConventional: conventionalViolation,
		CommitConventionGitmoji:      gitmojiViolation,
	}
)

// WorkspaceBranchRules holds the rules of branch names that do not depend on the repository.
type WorkspaceBranchRules struct {
	glob utilities.Glob
}

// Protected reports whether a branch matches one of the protected patterns.
func (r WorkspaceBranchRules) Protected(branch string, patterns []string) bool {
	for _, pattern := range patterns {
		if pattern == branch || r.glob.Matches(pattern, branch) {
			return true
		}
	}
	return false
}

// Slug turns a title into lower case words joined by hyphens, bounded in length.
func (WorkspaceBranchRules) Slug(title string) string {
	slug := strings.Trim(slugForbidden.ReplaceAllString(strings.ToLower(title), slugSeparator), slugSeparator)
	if len(slug) > maximumSlugLength {
		slug = strings.Trim(slug[:maximumSlugLength], slugSeparator)
	}
	return slug
}

// Kind returns the branch prefix of a demand type.
func (WorkspaceBranchRules) Kind(demandType string) string {
	if kind, known := branchKinds[demandType]; known {
		return kind
	}
	first, _, _ := strings.Cut(demandType, slugSeparator)
	if first == "" {
		return defaultBranchKind
	}
	return first
}

// Compose builds the branch name of a demand from the pattern of governance.
func (r WorkspaceBranchRules) Compose(pattern string, demandType string, demand string, title string) string {
	name := strings.NewReplacer(branchKindPlaceholder, r.Kind(demandType), branchDemandPlaceholder, strings.ToLower(demand), branchSlugPlaceholder, r.Slug(title)).Replace(pattern)
	return strings.TrimRight(name, slugSeparator+"/.")
}

// TaskBranch derives the branch of a task from the branch of its demand.
func (WorkspaceBranchRules) TaskBranch(demandBranch string, task string) string {
	return demandBranch + slugSeparator + strings.ToLower(task)
}

// Follows reports whether a name fits the pattern of governance, whatever the placeholders hold.
func (WorkspaceBranchRules) Follows(pattern string, name string) bool {
	expression := strings.NewReplacer(
		regexp.QuoteMeta(branchKindPlaceholder), branchWordExpression,
		regexp.QuoteMeta(branchDemandPlaceholder), branchPhraseExpression,
		regexp.QuoteMeta(branchSlugPlaceholder), branchPhraseExpression,
	).Replace(regexp.QuoteMeta(pattern))
	matcher, err := regexp.Compile("^" + expression + "$")
	return err == nil && matcher.MatchString(name)
}

// WorkspaceCommitRules holds the rules of commit messages.
type WorkspaceCommitRules struct{}

// Subject returns the first line of a message that is not a comment.
func (WorkspaceCommitRules) Subject(message string) string {
	for _, line := range strings.Split(message, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" && !strings.HasPrefix(trimmed, commitCommentPrefix) {
			return trimmed
		}
	}
	return ""
}

// Violations lists what a message breaks: the convention, a trailer of the harness that
// governance does not keep, or a marker that skips pipelines.
func (r WorkspaceCommitRules) Violations(message string, convention string, harnessCoAuthorAllowed bool) []string {
	subject := r.Subject(message)
	if subject == "" {
		return []string{"the message has no subject"}
	}
	violations := []string{}
	check, enforced := conventionViolations[convention]
	if enforced && !generatedSubject.MatchString(subject) {
		violations = appendNonEmpty(violations, check(subject))
	}
	if pipelineSkipMarker.MatchString(message) {
		violations = append(violations, "the message carries a marker that skips pipelines")
	}
	if harnessCoAuthorAllowed {
		return violations
	}
	for _, line := range strings.Split(message, "\n") {
		if harnessTrailer.MatchString(line) {
			return append(violations, "the message carries a trailer of the harness and governance does not keep it: "+strings.TrimSpace(line))
		}
	}
	return violations
}

// Compose writes a message in the convention from the title of a task, for a caller that gave no message.
func (WorkspaceCommitRules) Compose(convention string, demandType string, title string, reference string) string {
	kind, known := commitKinds[demandType]
	if !known {
		kind = defaultCommitKind
	}
	subjects := map[string]string{
		CommitConventionConventional: kind + ": " + title,
		CommitConventionGitmoji:      commitGitmoji[kind] + " " + kind + ": " + title,
	}
	subject, conventional := subjects[convention]
	if !conventional {
		subject = title
	}
	return strings.TrimSpace(subject) + "\n\n" + commitReferenceTrailer + reference + "\n"
}

func conventionalViolation(subject string) string {
	if conventionalSubject.MatchString(subject) {
		return ""
	}
	return "the subject does not follow Conventional Commits (type, optional scope, colon, subject): " + subject
}

func gitmojiViolation(subject string) string {
	prefix := gitmojiPrefix.FindString(subject)
	if prefix == "" {
		return "the subject does not start with a gitmoji: " + subject
	}
	return conventionalViolation(strings.TrimPrefix(subject, prefix))
}

func appendNonEmpty(values []string, value string) []string {
	if value == "" {
		return values
	}
	return append(values, value)
}
