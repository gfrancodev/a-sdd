package policies

import (
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	indexWeightIdentifier    = 4.0
	indexWeightTitle         = 3.0
	indexWeightKeywords      = 3.0
	indexWeightKind          = 1.5
	indexWeightSummary       = 1.0
	indexWeightPath          = 1.0
	indexPrefixFactor        = 0.5
	indexMinimumPrefix       = 3
	indexMinimumWord         = 2
	indexSaturation          = 1.2
	indexLengthNormalization = 0.75
	indexCoordinationFloor   = 0.5
)

var indexWord = regexp.MustCompile(`[a-z0-9]+`)

// indexProfile is the weighted bag of words of one entry.
type indexProfile struct {
	weights map[string]float64
	words   []string
	length  float64
}

// IndexRanker ranks index entries against search terms with a field weighted BM25: a term
// found in the identifier, the title or the keywords counts more than one found in the
// summary, and a rare term counts more than a common one.
type IndexRanker struct{}

// Terms splits a search text into the distinct lower case terms that are matched: every
// word, and every space separated token as written, so that an identifier matches whole.
func (r IndexRanker) Terms(query string) []string {
	seen := map[string]bool{}
	terms := []string{}
	for _, token := range strings.Fields(strings.ToLower(query)) {
		for _, candidate := range append([]string{token}, r.words(token)...) {
			if seen[candidate] || len(candidate) < indexMinimumWord {
				continue
			}
			seen[candidate] = true
			terms = append(terms, candidate)
		}
	}
	return terms
}

// Rank returns the entries that match at least one term, best first, at most limit of them.
func (r IndexRanker) Rank(entries []entities.IndexEntry, query string, limit int) []entities.IndexMatch {
	terms := r.Terms(query)
	if len(terms) == 0 || len(entries) == 0 {
		return []entities.IndexMatch{}
	}
	profiles, average := r.profiles(entries)
	frequencies := r.frequencies(profiles, terms)
	matches := []entities.IndexMatch{}
	for position, entry := range entries {
		score, matched := r.score(position, profiles[position], frequencies, terms, average, len(entries))
		if len(matched) == 0 {
			continue
		}
		matches = append(matches, entities.IndexMatch{Entry: entry, Score: score, Terms: matched})
	}
	sort.SliceStable(matches, func(left int, right int) bool { return r.before(matches[left], matches[right]) })
	if limit > 0 && len(matches) > limit {
		return matches[:limit]
	}
	return matches
}

func (r IndexRanker) profiles(entries []entities.IndexEntry) ([]indexProfile, float64) {
	profiles := make([]indexProfile, 0, len(entries))
	total := 0.0
	for _, entry := range entries {
		profile := indexProfile{weights: map[string]float64{}}
		profile = r.add(profile, r.identifierWords(entry.ID), indexWeightIdentifier)
		profile = r.add(profile, r.words(entry.Title), indexWeightTitle)
		profile = r.add(profile, r.words(strings.Join(entry.Keywords, " ")), indexWeightKeywords)
		profile = r.add(profile, r.words(entry.Kind), indexWeightKind)
		profile = r.add(profile, r.words(entry.Summary), indexWeightSummary)
		profile = r.add(profile, r.words(entry.Path), indexWeightPath)
		profile.words = r.vocabulary(profile)
		profiles = append(profiles, profile)
		total += profile.length
	}
	return profiles, total / float64(len(entries))
}

func (IndexRanker) add(profile indexProfile, words []string, weight float64) indexProfile {
	for _, word := range words {
		profile.weights[word] += weight
		profile.length += weight
	}
	return profile
}

// frequencies returns, per term, the weighted frequency of the term in every entry. A term
// that only starts a longer word counts for a fraction of an exact match.
func (r IndexRanker) frequencies(profiles []indexProfile, terms []string) map[string][]float64 {
	frequencies := map[string][]float64{}
	for _, term := range terms {
		perEntry := make([]float64, len(profiles))
		for position, profile := range profiles {
			perEntry[position] = profile.weights[term] + r.prefixed(profile, term)
		}
		frequencies[term] = perEntry
	}
	return frequencies
}

func (IndexRanker) prefixed(profile indexProfile, term string) float64 {
	if len(term) < indexMinimumPrefix {
		return 0
	}
	partial := 0.0
	for _, word := range profile.words {
		if word != term && strings.HasPrefix(word, term) {
			partial += profile.weights[word] * indexPrefixFactor
		}
	}
	return partial
}

// vocabulary returns the distinct words of a profile in a fixed order, so that sums over
// them give the same score on every run.
func (IndexRanker) vocabulary(profile indexProfile) []string {
	words := make([]string, 0, len(profile.weights))
	for word := range profile.weights {
		words = append(words, word)
	}
	sort.Strings(words)
	return words
}

// identifierWords returns the words of an identifier and the identifier as written, so that
// a search for the whole identifier finds it first.
func (r IndexRanker) identifierWords(identifier string) []string {
	words := r.words(identifier)
	whole := strings.ToLower(identifier)
	if len(words) == 1 && words[0] == whole {
		return words
	}
	return append(words, whole)
}

func (r IndexRanker) score(position int, profile indexProfile, frequencies map[string][]float64, terms []string, average float64, total int) (float64, []string) {
	score := 0.0
	matched := []string{}
	for _, term := range terms {
		frequency := frequencies[term][position]
		if frequency == 0 {
			continue
		}
		matched = append(matched, term)
		containing := r.containing(frequencies[term])
		rarity := math.Log(1 + (float64(total)-float64(containing)+0.5)/(float64(containing)+0.5))
		normalization := indexSaturation * (1 - indexLengthNormalization + indexLengthNormalization*profile.length/average)
		score += rarity * frequency * (indexSaturation + 1) / (frequency + normalization)
	}
	coordination := indexCoordinationFloor + (1-indexCoordinationFloor)*float64(len(matched))/float64(len(terms))
	return score * coordination, matched
}

func (IndexRanker) containing(frequencies []float64) int {
	count := 0
	for _, frequency := range frequencies {
		if frequency > 0 {
			count++
		}
	}
	return count
}

// before orders two matches: higher score first, then documents before records, then by
// identifier, path and line so that equal input always gives the same order.
func (IndexRanker) before(left entities.IndexMatch, right entities.IndexMatch) bool {
	if left.Score != right.Score {
		return left.Score > right.Score
	}
	if left.Entry.Level != right.Entry.Level {
		return left.Entry.Level == entities.IndexLevelDocument
	}
	if left.Entry.ID != right.Entry.ID {
		return left.Entry.ID < right.Entry.ID
	}
	if left.Entry.Path != right.Entry.Path {
		return left.Entry.Path < right.Entry.Path
	}
	return left.Entry.Line < right.Entry.Line
}

func (IndexRanker) words(text string) []string {
	words := []string{}
	for _, word := range indexWord.FindAllString(strings.ToLower(text), -1) {
		if len(word) >= indexMinimumWord {
			words = append(words, word)
		}
	}
	return words
}
