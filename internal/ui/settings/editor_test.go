package settings

import (
	"testing"
	"time"

	appsettings "github.com/caelyreth/incipit/internal/app/settings"
	"github.com/egoist/mygo/ui"
)

// The Editor page is the program's catalog: turning a policy off is a
// policy value, and folds its options away.
func TestEditorPageTurnsAPolicyOff(t *testing.T) {
	product := appsettings.DefaultState()
	state := New()
	state.Data = product.Data()
	state.Apply = func(change appsettings.Change) {
		if _, err := product.Apply(change); err != nil {
			t.Fatal(err)
		}
		state.Data = product.Data()
	}
	tester := ui.NewTester(state.cards(appsettings.Editor), 600, 2400)
	tester.Frame()
	tester.Advance(2600 * time.Millisecond)
	for _, text := range []string{"Markdown", "Notation", "Asterisks for emphasis", "Mark notation"} {
		if !tester.HasText(text) {
			t.Fatalf("no %q in %#v", text, tester.Texts())
		}
	}
	toggle, ok := tester.AccessByRole(ui.RoleSwitch, "Markdown")
	if !ok {
		t.Fatal("no Markdown switch")
	}
	tester.ClickAt(toggle.Bounds.X+toggle.Bounds.W/2, toggle.Bounds.Y+toggle.Bounds.H/2)
	tester.Advance(time.Second)
	if product.Policy["markdown.enabled"] != false {
		t.Fatalf("policy values %v", product.Policy)
	}
	if !tester.HasText("Turn on to adjust 10 options.") {
		t.Fatalf("texts %#v", tester.Texts())
	}
}

func TestEditorPageOffersNearbyContentSelection(test *testing.T) {
	product := appsettings.DefaultState()
	state := New()
	state.Query = "Select nearby content from spaces"
	state.Data = product.Data()
	state.Apply = func(change appsettings.Change) {
		if _, err := product.Apply(change); err != nil {
			test.Fatal(err)
		}
		state.Data = product.Data()
	}
	tester := ui.NewTester(state.cards(appsettings.Editor), 600, 800)
	tester.Advance(time.Second)
	toggle, ok := tester.AccessByRole(ui.RoleSwitch, state.Query)
	if !ok {
		test.Fatal("no nearby-content switch")
	}
	before := product.Program
	tester.ClickAt(toggle.Bounds.X+toggle.Bounds.W/2, toggle.Bounds.Y+toggle.Bounds.H/2)
	if product.Policy["words.nearbyContent"] != true || product.Program == before {
		test.Fatal("the nearby-content switch did not recompile the words policy")
	}
}

// The statistics card folds like the other policy cards: master off, its
// three counts fold away, only without the turn-on hint. Turning the
// master back on unfolds them with their choices as they were.
func TestStatisticsCountsFoldWhileMasterOff(t *testing.T) {
	product := appsettings.DefaultState()
	state := New()
	state.Data = product.Data()
	state.Apply = func(change appsettings.Change) {
		if _, err := product.Apply(change); err != nil {
			t.Fatal(err)
		}
		state.Data = product.Data()
	}
	// The card alone, unsearched: searched, a card stays open on what the
	// query finds in it, master off or not.
	card := func(c *ui.Context) {
		c.SetTheme(state.Theme.MyGoTheme())
		state.SectionView(c, state.Theme.Semantic(), "Editor/statistics", "")
	}
	tester := ui.NewTester(card, 600, 800)
	tester.Advance(time.Second)
	click := func(label string) {
		toggle, ok := tester.AccessByRole(ui.RoleSwitch, label)
		if !ok {
			t.Fatalf("no %s switch in %#v", label, tester.Texts())
		}
		tester.ClickAt(toggle.Bounds.X+toggle.Bounds.W/2, toggle.Bounds.Y+toggle.Bounds.H/2)
		tester.Advance(2600 * time.Millisecond)
	}
	// A choice to see restored: CJK characters off, the rest on.
	click("CJK characters")
	if product.Policy["statistics.cjk"] != false {
		t.Fatalf("policy values %v", product.Policy)
	}
	click("Statistics")
	if product.Policy["statistics.enabled"] != false {
		t.Fatalf("policy values %v", product.Policy)
	}
	for _, text := range []string{"Words", "Characters", "CJK characters"} {
		if tester.HasText(text) {
			t.Fatalf("folded card still shows %q in %#v", text, tester.Texts())
		}
	}
	if tester.HasText("Turn on to adjust 3 options.") {
		t.Fatalf("hint shown in %#v", tester.Texts())
	}
	click("Statistics")
	if _, off := product.Policy["statistics.enabled"]; off {
		t.Fatalf("policy values %v", product.Policy)
	}
	for _, text := range []string{"Words", "Characters", "CJK characters"} {
		if !tester.HasText(text) {
			t.Fatalf("no %q in %#v", text, tester.Texts())
		}
	}
	if product.Policy["statistics.cjk"] != false {
		t.Fatalf("count choice not restored: %v", product.Policy)
	}
}
