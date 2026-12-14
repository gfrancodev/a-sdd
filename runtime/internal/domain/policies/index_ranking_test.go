package policies

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func rankingEntries() []entities.IndexEntry {
	return []entities.IndexEntry{
		{ID: "skill.verification", Kind: "skill", Title: "Verification", Summary: "Verify a task or a demand and record evidence.", Path: "skills/verification/SKILL.md", Level: entities.IndexLevelDocument, Keywords: []string{"verify", "evidence"}},
		{ID: "skill.testing", Kind: "skill", Title: "Testing", Summary: "Write and run tests. Verification of behavior is done with evidence of the task.", Path: "skills/testing/SKILL.md", Level: entities.IndexLevelDocument},
		{ID: "task.verification", Kind: "gate", Summary: "Every blocking hook passed and every criterion has evidence.", Path: "gates/task-verification.xml", Line: 3, Level: entities.IndexLevelRecord},
		{ID: "policy.recovery", Kind: "protocol-policy", Title: "Recovery", Summary: "How the agent returns to a correct state after a failed control.", Path: "policies/recovery.xml", Level: entities.IndexLevelDocument},
		{ID: "glossary.core", Kind: "glossary", Summary: "Vocabulary of the documents.", Path: "glossary/core.xml", Level: entities.IndexLevelDocument},
		{ID: "verifications", Kind: "collection", Summary: "Verification records of the tasks of a demand.", Path: "semantic/collections.xml", Line: 60, Level: entities.IndexLevelRecord},
	}
}

func TestIndexRankerRank(t *testing.T) {
	ranker := IndexRanker{}
	matches := ranker.Rank(rankingEntries(), "verification", 10)
	if len(matches) != 4 {
		t.Fatalf("expected 4 matches, got %d: %+v", len(matches), matches)
	}
	if matches[0].Entry.ID != "skill.verification" {
		t.Fatalf("identifier, title and keywords must outrank a summary mention, got %s first", matches[0].Entry.ID)
	}
	if matches[len(matches)-1].Entry.ID != "skill.testing" {
		t.Fatalf("a mention in the summary only must rank last, got %s", matches[len(matches)-1].Entry.ID)
	}
	for position := 1; position < len(matches); position++ {
		if matches[position-1].Score < matches[position].Score {
			t.Fatalf("scores must not increase: %v then %v", matches[position-1].Score, matches[position].Score)
		}
	}
}

func TestIndexRankerPrefersTheWholeIdentifier(t *testing.T) {
	matches := IndexRanker{}.Rank(rankingEntries(), "task.verification", 3)
	if len(matches) == 0 || matches[0].Entry.ID != "task.verification" {
		t.Fatalf("the entry with the identifier searched must come first, got %+v", matches)
	}
}

func TestIndexRankerRewardsEveryTerm(t *testing.T) {
	matches := IndexRanker{}.Rank(rankingEntries(), "recovery failed control", 10)
	if len(matches) == 0 || matches[0].Entry.ID != "policy.recovery" {
		t.Fatalf("the entry that holds every term must come first, got %+v", matches)
	}
	if len(matches[0].Terms) != 3 {
		t.Fatalf("the match must report the terms found, got %v", matches[0].Terms)
	}
}

func TestIndexRankerMatchesPrefixesLower(t *testing.T) {
	entries := []entities.IndexEntry{
		{ID: "a", Kind: "skill", Summary: "verify the task", Level: entities.IndexLevelDocument},
		{ID: "b", Kind: "skill", Summary: "verification of the task", Level: entities.IndexLevelDocument},
		{ID: "c", Kind: "skill", Summary: "nothing related here", Level: entities.IndexLevelDocument},
	}
	matches := IndexRanker{}.Rank(entries, "verif", 10)
	if len(matches) != 2 {
		t.Fatalf("a prefix must match the two words it starts, got %+v", matches)
	}
	exact := IndexRanker{}.Rank(entries, "verify", 10)
	if len(exact) != 1 || exact[0].Entry.ID != "a" {
		t.Fatalf("an exact word must match its entry only, got %+v", exact)
	}
}

func TestIndexRankerIsDeterministicAndBounded(t *testing.T) {
	ranker := IndexRanker{}
	first := ranker.Rank(rankingEntries(), "verification evidence task", 2)
	if len(first) != 2 {
		t.Fatalf("the limit must be respected, got %d", len(first))
	}
	for run := 0; run < 20; run++ {
		again := ranker.Rank(rankingEntries(), "verification evidence task", 2)
		for position := range first {
			if again[position].Entry.ID != first[position].Entry.ID || again[position].Score != first[position].Score {
				t.Fatalf("run %d differs at %d: %+v and %+v", run, position, first[position], again[position])
			}
		}
	}
	if len(ranker.Rank(rankingEntries(), "a !", 5)) != 0 {
		t.Fatalf("a search without a usable term must match nothing")
	}
	if len(ranker.Rank(nil, "verification", 5)) != 0 {
		t.Fatalf("an empty index must match nothing")
	}
}

func TestIndexRankerTerms(t *testing.T) {
	terms := IndexRanker{}.Terms("Task.Verification  task x")
	expected := []string{"task.verification", "task", "verification"}
	if len(terms) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, terms)
	}
	for position, term := range expected {
		if terms[position] != term {
			t.Fatalf("expected %v, got %v", expected, terms)
		}
	}
}
