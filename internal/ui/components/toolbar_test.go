package components

import (
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// A bar's groups hold while what they are offered for keeps changing, as
// a selection being dragged: a new set is taken once it has stood, each
// group shown taking its tools' states as they are meanwhile.
func TestToolGroupsSettleBeforeTheyChange(t *testing.T) {
	marks := ToolGroup{Key: "marks", Tools: []Tool{{ID: "strong"}}}
	kind := ToolGroup{Key: "kind", Tools: []Tool{{ID: "paragraph"}}}
	on := ToolGroup{Key: "marks", Tools: []Tool{{ID: "strong", On: true}}}
	var s ToolSettle
	at := time.Unix(100, 0)
	keys := func(groups []ToolGroup) []string {
		var out []string
		for _, g := range groups {
			out = append(out, g.Key)
		}
		return out
	}

	s.settled([]ToolGroup{kind, marks}, at)
	got, wait := s.settled([]ToolGroup{on}, at.Add(50*time.Millisecond))
	if len(got) != 2 || wait <= 0 || !got[1].Tools[0].On {
		t.Fatalf("A new set at once shows %v (wait %v), want both held, the marks as they are now.", keys(got), wait)
	}
	s.settled([]ToolGroup{kind, marks}, at.Add(100*time.Millisecond))
	got, _ = s.settled([]ToolGroup{on}, at.Add(250*time.Millisecond))
	if len(got) != 2 {
		t.Fatalf("A set that changed back and forth was taken before it stood: %v.", keys(got))
	}
	got, wait = s.settled([]ToolGroup{on}, at.Add(500*time.Millisecond))
	if len(got) != 1 || wait != 0 {
		t.Fatalf("A set that stood is not taken: %v.", keys(got))
	}
}

func TestPopoverTransitionFlipsWithAttachment(t *testing.T) {
	tr := PopoverTransition(theme.DefaultUIFontSize)
	if tr.Enter == nil || tr.Exit == nil {
		t.Fatal("PopoverTransition missing Enter or Exit")
	}
	if tr.Enter.Y >= 0 || tr.Exit.Y >= 0 || !tr.Enter.Flip || !tr.Exit.Flip {
		t.Fatalf("PopoverTransition = enter %+v exit %+v, want negative Y with Flip enabled", tr.Enter, tr.Exit)
	}

	semantic := theme.DefaultSettings().Semantic()
	open := ""
	var settle ToolSettle
	groups := []ToolGroup{{
		Key:   "kind",
		Label: "Block",
		Shape: ToolChoice,
		Tools: []Tool{
			{ID: "paragraph", Label: "Paragraph", Enabled: true, On: true},
			{ID: "heading", Label: "Heading 1", Enabled: true},
		},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Justify(ui.End).Padding(12).Children(func() {
			ToolBar{
				Key:     "dock",
				Label:   "Dock",
				Groups:  groups,
				Room:    400,
				Animate: true,
				Side:    HintAbove,
				Open:    &open,
				Settle:  &settle,
			}.View(c, semantic)
		})
	}, 440, 260)
	tt.Frame()

	trigger, ok := tt.Find("Paragraph")
	if !ok {
		t.Fatalf("trigger not found in %v", tt.Texts())
	}
	if err := tt.Click("Paragraph"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	item, ok := tt.Find("Heading 1")
	if !ok {
		t.Fatalf("popover item not found after opening: %v", tt.Texts())
	}
	if item.Y+item.H > trigger.Y {
		t.Fatalf("bottom-docked choice popover item %v did not flip above trigger %v", item, trigger)
	}
}

// A lifting bar keeps its lift while its menu stands open, the pointer
// travelled up into the menu or away altogether: the menu is the bar
// still in use. The menu gone and the pointer gone, it settles back;
// the pointer back on it, it lifts as it ever did.
func TestToolBarLiftIsHeldWhileItsMenuStands(t *testing.T) {
	semantic := theme.DefaultSettings().Semantic()
	open := ""
	groups := []ToolGroup{{
		Key:   "kind",
		Label: "Block",
		Shape: ToolChoice,
		Tools: []Tool{
			{ID: "paragraph", Label: "Paragraph", Enabled: true, On: true},
			{ID: "heading", Label: "Heading 1", Enabled: true},
		},
	}}
	tester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.DefaultSettings().MyGoTheme())
		ui.Row(c).Fill().Justify(ui.Center).AlignItems(ui.End).Padding(12).Children(func() {
			ToolBar{
				Key: "dock", Label: "Writing actions", Groups: groups, Room: 400,
				Animate: true, Capsule: true, Lift: true, Side: HintAbove, Open: &open,
			}.View(c, semantic)
		})
	}, 500, 260)
	tester.Frame()
	width := func() float32 {
		r, _ := tester.Find("Writing actions")
		return r.W
	}
	rest := width()
	dock, _ := tester.Find("Writing actions")
	tester.Move(dock.X+dock.W/2, dock.Y+dock.H/2)
	tester.Advance(MotionScene * 3)
	tester.Frame()
	grown := width()
	if grown < rest*(1+HoverGrow*0.8) {
		t.Fatalf("under the pointer the bar should lift: %v to %v", rest, grown)
	}
	if err := tester.Click("Paragraph"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if open != "kind" {
		t.Fatalf("the menu should stand open, open is %q", open)
	}
	if _, ok := tester.Find("Heading 1"); !ok {
		t.Fatalf("menu item not found after opening: %v", tester.Texts())
	}
	tester.Move(20, 20)
	tester.Advance(MotionScene * 3)
	tester.Frame()
	if held := width(); held < grown-0.5 || held > grown+0.5 {
		t.Fatalf("the menu standing, the lift should hold at %v, not sink to %v", grown, held)
	}
	open = ""
	tester.Frame()
	tester.Advance(MotionScene * 3)
	tester.Frame()
	if back := width(); back < rest-0.5 || back > rest+0.5 {
		t.Fatalf("the menu gone and the pointer gone, it should settle back to %v, not stand at %v", rest, back)
	}
	dock, _ = tester.Find("Writing actions")
	tester.Move(dock.X+dock.W/2, dock.Y+dock.H/2)
	tester.Advance(MotionScene * 3)
	tester.Frame()
	if again := width(); again < rest*(1+HoverGrow*0.8) {
		t.Fatalf("the pointer back on it, it should lift again: %v to %v", rest, again)
	}
}
