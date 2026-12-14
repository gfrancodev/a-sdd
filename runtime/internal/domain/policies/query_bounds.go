package policies

import (
	"strconv"
	"unicode/utf8"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	queryTruncationItems = "more items matched than the limit of "
	queryTruncationBytes = "the result passed the limit of "
	queryTruncationUnit  = " bytes"
)

// QueryResultLimiter cuts a list of matched items to the item and byte limits of a result
// and says why it was cut.
type QueryResultLimiter struct{}

// Apply keeps the items that fit the bounds. It returns the kept items, their size in bytes
// and the reason of the truncation, empty when nothing was cut. Exhausted tells whether the
// evaluation collected every match or stopped early.
func (l QueryResultLimiter) Apply(items []entities.QueryItem, exhausted bool, bounds entities.QueryBounds) ([]entities.QueryItem, int, string) {
	kept := []entities.QueryItem{}
	used := 0
	for index, item := range items {
		if index >= bounds.Items {
			return kept, used, queryTruncationItems + strconv.Itoa(bounds.Items)
		}
		remaining := bounds.Bytes - used
		if remaining <= 0 {
			return kept, used, queryTruncationBytes + strconv.Itoa(bounds.Bytes) + queryTruncationUnit
		}
		if item.Bytes > remaining {
			cut := l.cut(item, remaining)
			return append(kept, cut), used + cut.Bytes, queryTruncationBytes + strconv.Itoa(bounds.Bytes) + queryTruncationUnit
		}
		kept = append(kept, item)
		used += item.Bytes
	}
	if !exhausted {
		return kept, used, queryTruncationItems + strconv.Itoa(bounds.Items)
	}
	return kept, used, ""
}

// cut shortens the value of an item to a number of bytes without splitting a character.
func (QueryResultLimiter) cut(item entities.QueryItem, size int) entities.QueryItem {
	if size >= len(item.Value) {
		return item
	}
	end := size
	for end > 0 && !utf8.RuneStart(item.Value[end]) {
		end--
	}
	item.Value = item.Value[:end]
	item.Bytes = len(item.Value)
	item.Truncated = true
	return item
}
