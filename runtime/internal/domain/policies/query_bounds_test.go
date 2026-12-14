package policies

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func queryItemsOf(sizes ...int) []entities.QueryItem {
	items := make([]entities.QueryItem, 0, len(sizes))
	for _, size := range sizes {
		items = append(items, entities.QueryItem{Value: strings.Repeat("a", size), Bytes: size})
	}
	return items
}

func TestQueryResultLimiterApply(t *testing.T) {
	cases := []struct {
		name       string
		items      []entities.QueryItem
		exhausted  bool
		bounds     entities.QueryBounds
		kept       int
		bytes      int
		truncation string
	}{
		{name: "fits", items: queryItemsOf(10, 20), exhausted: true, bounds: entities.QueryBounds{Items: 5, Bytes: 100}, kept: 2, bytes: 30},
		{name: "empty", items: queryItemsOf(), exhausted: true, bounds: entities.QueryBounds{Items: 5, Bytes: 100}, kept: 0, bytes: 0},
		{name: "one item too many", items: queryItemsOf(10, 10, 10), exhausted: true, bounds: entities.QueryBounds{Items: 2, Bytes: 100}, kept: 2, bytes: 20, truncation: "more items matched than the limit of 2"},
		{name: "evaluation stopped early", items: queryItemsOf(10, 10), exhausted: false, bounds: entities.QueryBounds{Items: 2, Bytes: 100}, kept: 2, bytes: 20, truncation: "more items matched than the limit of 2"},
		{name: "item cut at the byte limit", items: queryItemsOf(60, 60), exhausted: true, bounds: entities.QueryBounds{Items: 5, Bytes: 100}, kept: 2, bytes: 100, truncation: "the result passed the limit of 100 bytes"},
		{name: "nothing after the byte limit", items: queryItemsOf(100, 5), exhausted: true, bounds: entities.QueryBounds{Items: 5, Bytes: 100}, kept: 1, bytes: 100, truncation: "the result passed the limit of 100 bytes"},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			kept, size, truncation := QueryResultLimiter{}.Apply(current.items, current.exhausted, current.bounds)
			if len(kept) != current.kept || size != current.bytes || truncation != current.truncation {
				t.Fatalf("expected %d items, %d bytes, %q; got %d items, %d bytes, %q", current.kept, current.bytes, current.truncation, len(kept), size, truncation)
			}
			total := 0
			for _, item := range kept {
				total += len(item.Value)
			}
			if total != size || total > current.bounds.Bytes {
				t.Fatalf("the kept values hold %d bytes, reported %d, limit %d", total, size, current.bounds.Bytes)
			}
		})
	}
}

func TestQueryResultLimiterCutsOnCharacterBoundary(t *testing.T) {
	value := strings.Repeat("é", 10)
	kept, size, truncation := QueryResultLimiter{}.Apply([]entities.QueryItem{{Value: value, Bytes: len(value)}}, true, entities.QueryBounds{Items: 1, Bytes: 7})
	if truncation == "" || len(kept) != 1 || !kept[0].Truncated {
		t.Fatalf("the item must be cut and marked, got %+v %q", kept, truncation)
	}
	if !utf8.ValidString(kept[0].Value) || size != 6 {
		t.Fatalf("the cut must keep whole characters: %q with %d bytes", kept[0].Value, size)
	}
}

func TestQueryLimitsItems(t *testing.T) {
	limits := DefaultQueryLimits()
	cases := []struct{ declared, requested, expected int }{
		{0, 0, limits.DefaultItems},
		{30, 0, 30},
		{30, 5, 5},
		{30, 100, 100},
		{0, 100000, limits.MaximumItems},
		{100000, 0, limits.MaximumItems},
	}
	for _, current := range cases {
		if got := limits.Items(current.declared, current.requested); got != current.expected {
			t.Errorf("Items(%d, %d) = %d, expected %d", current.declared, current.requested, got, current.expected)
		}
	}
}
