package components

import (
	"testing"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

func TestActionDockKeepsDocumentTextInputFocus(t *testing.T) {
	text := ""
	clicked := false
	tester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.DefaultSettings().MyGoTheme())
		ui.Column(c).Fill().Padding(12).Children(func() {
			ui.TextInputBase(c.Key("document"), &text).AutoFocus().Label("Document")
			ActionDock{
				Key: "actions", Label: "Writing actions",
				Groups: []ActionGroup{{
					Label: "Formatting",
					Actions: []func(){
						func() {
							IconButton{
								Key: "bold", Label: "Bold", Icon: IconBold.SVG(),
								Style: SubtleButton, Size: MediumButton,
								Action: func() { clicked = true },
							}.View(c, theme.DefaultSettings().Semantic())
						},
					},
				}},
			}.View(c, theme.DefaultSettings().Semantic())
		})
	}, 500, 160)
	tester.Frame()
	if active, _ := tester.TextInputActive(); !active {
		t.Fatal("document input was not active")
	}
	if err := tester.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Fatal("dock action did not run")
	}
	if active, _ := tester.TextInputActive(); !active {
		t.Fatal("dock action removed document text-input focus")
	}
}

func TestActionDockIsOneKeyboardFocusGroup(t *testing.T) {
	semantic := theme.DefaultSettings().Semantic()
	view := func(c *ui.Context) {
		c.SetTheme(theme.DefaultSettings().MyGoTheme())
		ui.Column(c).Fill().Padding(12).Children(func() {
			Button{Key: "before", Label: "Before"}.View(c, semantic)
			ActionDock{
				Key: "actions", Label: "Writing actions",
				Groups: []ActionGroup{{
					Label: "Formatting",
					Actions: []func(){
						func() {
							IconButton{Key: "bold", Label: "Bold", Icon: IconBold.SVG()}.
								View(c, semantic)
						},
						func() {
							IconButton{Key: "italic", Label: "Italic", Icon: IconItalic.SVG()}.
								View(c, semantic)
						},
					},
				}},
			}.View(c, semantic)
			Button{Key: "after", Label: "After"}.View(c, semantic)
		})
	}
	tester := ui.NewTester(view, 500, 220)
	tester.Frame()
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("Before") {
		t.Fatal("Tab did not enter the controls before the dock")
	}
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("Bold") {
		t.Fatal("the dock is not one Tab stop")
	}
	tester.Key(0, ui.KeyRight)
	if !tester.Focused("Italic") {
		t.Fatal("Right did not move within the dock")
	}
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("After") {
		t.Fatal("Tab did not leave the dock")
	}
}

// A lifting dock grows a little about its centre under the pointer,
// as the nav capsule does, and settles back as the pointer leaves;
// its shadow, counted from the same hover, is nothing at rest and
// extremely faint at full lift.
func TestActionDockLiftsUnderThePointer(t *testing.T) {
	if fall, blur, spread, alpha := LiftShadow(0, 1, false); fall != 0 || blur != 0 || spread != 0 || alpha != 0 {
		t.Fatalf("at rest there should be no shadow at all: %v %v %v %v", fall, blur, spread, alpha)
	}
	if _, _, _, alpha := LiftShadow(1, 1, false); alpha <= 0 || alpha > 0.12 {
		t.Fatalf("at full lift the shadow should be extremely faint: %v", alpha)
	}
	semantic := theme.DefaultSettings().Semantic()
	tester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.DefaultSettings().MyGoTheme())
		ui.Row(c).Fill().Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ActionDock{
				Key: "actions", Label: "Writing actions", Animate: true, Capsule: true, Lift: true,
				Groups: []ActionGroup{{Key: "formatting", Label: "Formatting", Actions: []func(){
					func() {
						IconButton{Key: "bold", Label: "Bold", Icon: IconBold.SVG(), Style: SubtleButton, Size: MediumButton}.View(c, semantic)
					},
					func() {
						IconButton{Key: "italic", Label: "Italic", Icon: IconItalic.SVG(), Style: SubtleButton, Size: MediumButton}.View(c, semantic)
					},
				}}},
			}.View(c, semantic)
		})
	}, 500, 160)
	tester.Frame()
	rest, _ := tester.Find("Writing actions")
	tester.Move(rest.X+rest.W/2, rest.Y+rest.H/2)
	tester.Advance(MotionScene * 3)
	tester.Frame()
	grown, _ := tester.Find("Writing actions")
	if grown.W < rest.W*(1+HoverGrow*0.8) || grown.W > rest.W*1.04 {
		t.Fatalf("under the pointer the dock should grow a little, and only a little: %v to %v", rest.W, grown.W)
	}
	if mid, want := grown.X+grown.W/2, rest.X+rest.W/2; mid < want-1 || mid > want+1 {
		t.Fatalf("it should grow about its centre, not drift: %v to %v", rest, grown)
	}
	tester.Move(20, 20)
	tester.Advance(MotionScene * 3)
	tester.Frame()
	back, _ := tester.Find("Writing actions")
	if back.W < rest.W-0.5 || back.W > rest.W+0.5 {
		t.Fatalf("the pointer gone, it should settle back: %v to %v", grown.W, back.W)
	}
}

// A group coming into a dock grows the dock about it, its width going
// through those between, not at once: MyGo collapses the group alone.
func TestActionDockGrowsAsAGroupComes(t *testing.T) {
	semantic := theme.DefaultSettings().Semantic()
	more := false
	tester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.DefaultSettings().MyGoTheme())
		button := func(key string) func() {
			return func() {
				IconButton{Key: key, Label: key, Icon: IconBold.SVG(), Style: SubtleButton, Size: MediumButton}.View(c, semantic)
			}
		}
		groups := []ActionGroup{{Key: "first", Label: "First", Actions: []func(){button("One"), button("Two")}}}
		if more {
			groups = append(groups, ActionGroup{Key: "more", Label: "More", Actions: []func(){button("Three")}})
		}
		ui.Row(c).Fill().Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ActionDock{Key: "actions", Label: "Writing actions", Groups: groups, Room: 400, Animate: true}.View(c, semantic)
		})
	}, 500, 160)
	tester.Frame()
	width := func() float32 {
		r, _ := tester.Find("Writing actions")
		return r.W
	}
	from := width()
	more = true
	tester.Frame()
	tester.Advance(MotionScene / 3)
	tester.Frame()
	between := width()
	tester.Advance(MotionScene * 3)
	tester.Frame()
	to := width()
	if !(from < between && between < to) {
		t.Fatalf("The dock should grow from %v to %v through the widths between, but stood at %v on the way.",
			from, to, between)
	}
}
