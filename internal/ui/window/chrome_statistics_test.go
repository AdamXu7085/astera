package window

import (
	"testing"

	"github.com/caelyreth/incipit/internal/editor/policies/statistics"
)

// TestFooterSaysPageAndSelectionTotals spells the page's counts, and a
// selection's against them.
func TestFooterSaysPageAndSelectionTotals(t *testing.T) {
	page := statistics.Counts{Words: 1204, Characters: 5210, CJK: 3}
	all := statVisibility{words: true, characters: true, cjk: true}
	if got, want := formatStatistics(page, nil, all), "1,204 words  ·  5,210 characters  ·  3 CJK"; got != want {
		t.Fatalf("page = %q, want %q", got, want)
	}
	selection := statistics.Counts{Words: 1, Characters: 4, CJK: 1}
	if got, want := formatStatistics(page, &selection, all),
		"1 word of 1,204 words  ·  4 characters of 5,210 characters  ·  1 of 3 CJK"; got != want {
		t.Fatalf("selection = %q, want %q", got, want)
	}
	if got, want := formatStatistics(statistics.Counts{}, &statistics.Counts{}, all), "0 words of 0 words  ·  0 characters of 0 characters"; got != want {
		t.Fatalf("empty selection = %q, want %q", got, want)
	}
	noCJK := statVisibility{words: true, characters: true}
	if got, want := formatStatistics(page, nil, noCJK), "1,204 words  ·  5,210 characters"; got != want {
		t.Fatalf("page without CJK = %q, want %q", got, want)
	}
	if got := formatStatistics(page, &selection, statVisibility{}); got != "" {
		t.Fatalf("nothing shown = %q, want empty", got)
	}
}
