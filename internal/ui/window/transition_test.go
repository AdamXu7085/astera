package window

import (
	"strings"
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/editor/vocab"
	"github.com/caelyreth/incipit/locales"
	"github.com/egoist/mygo/ui"
)

func TestLongDocumentZoomUsesPreviewOnlyOnReturnAndRestoresInput(t *testing.T) {
	app, err := NewAppState()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	app.Shell.Appearance.Motion = true
	app.Product.Presentation.Typewriter = false
	tt := ui.NewTester(app.View, 3008, 1692)
	tt.SetScale(2)
	el := app.pageElement()
	el.Editor.Do(vocab.Paste{Text: strings.Repeat("A long paragraph with **bold**, *italic* and 中文.\n\n", 300)}, tt.Now())
	el.Editor.Do(vocab.Move{Unit: vocab.ToPageEdge, Dir: vocab.Backward}, tt.Now())
	app.Shell.ShowDesk()
	run(tt, 48*time.Millisecond)
	if el.Transition {
		t.Fatal("opening unexpectedly uses a blurry snapshot")
	}
	run(tt, time.Second)
	if el.Transition {
		t.Fatal("editor still frozen at rest")
	}
	el.RestoreScroll(420)
	run(tt, 100*time.Millisecond)
	for cycle := 0; cycle < 2; cycle++ {
		app.Shell.ShowField()
		tt.Frame()
		if el.Transition {
			t.Fatal("full-size page blurred before return started")
		}
		tt.Advance(8 * time.Millisecond)
		tt.Frame()
		if el.Transition {
			t.Fatal("page blurred before visibly shrinking")
		}
		run(tt, 72*time.Millisecond)
		if !el.Transition {
			t.Fatal("closing still builds live editor")
		}
		tt.Image()
		if cycle == 0 {
			run(tt, 400*time.Millisecond)
		} // Also reverse a flight before it lands.
		app.Shell.ShowDesk()
		run(tt, 48*time.Millisecond)
		if el.Transition {
			t.Fatal("opening unexpectedly uses a blurry snapshot")
		}
		tt.Image()
		run(tt, time.Second)
		if el.Transition {
			t.Fatal("snapshot did not hand back to editor")
		}
		if got := el.ScrollY(); got != 420 {
			t.Fatalf("reading position changed: %v", got)
		}
	}
	tt.Type("After zoom ")
	if !strings.Contains(pageText(app), "After zoom") {
		t.Fatal("text input did not resume")
	}
}

func TestCloseButtonKeepsLastDocumentUntilReturnEnds(t *testing.T) {
	app, err := NewAppState()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	app.Shell.Appearance.Motion = true
	tt := ui.NewTester(app.View, 1260, 850)
	el := app.pageElement()
	el.Editor.Do(vocab.Paste{Text: strings.Repeat("Closing should shrink this document, not an empty desk.\n\n", 100)}, tt.Now())
	app.Shell.ShowDesk()
	run(tt, 3*time.Second)
	if len(app.Shell.Open) != 1 {
		t.Fatal("fixture must have exactly one column")
	}
	title := app.Shell.Open[0].Title
	if err := tt.Click(locales.CloseNamed(title)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.Shell.OnDesk() {
		t.Fatal("close button did not begin return")
	}
	if len(app.Shell.Open) != 1 || app.frontEditor() != el {
		t.Fatal("last editor closed before animation")
	}
	run(tt, 80*time.Millisecond)
	if !el.Transition || len(app.Shell.Open) != 1 || app.frontEditor() != el {
		t.Fatal("return lost document preview")
	}
	tt.Image()
	run(tt, time.Second)
	if len(app.Shell.Open) != 0 {
		t.Fatal("close did not finish after return")
	}
	tt.Frame()
	tt.Image()
}

func TestReopeningCancelsPendingCloseButton(t *testing.T) {
	app, err := NewAppState()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	app.Shell.Appearance.Motion = true
	tt := ui.NewTester(app.View, 1260, 850)
	app.pageElement().Editor.Do(vocab.Type{Text: "Keep this document"}, tt.Now())
	app.Shell.ShowDesk()
	run(tt, 3*time.Second)
	if err := tt.Click(locales.CloseNamed(app.Shell.Open[0].Title)); err != nil {
		t.Fatal(err)
	}
	run(tt, 80*time.Millisecond)
	app.Shell.ShowDesk()
	run(tt, time.Second)
	app.Shell.ShowField()
	run(tt, 400*time.Millisecond)
	if len(app.Shell.Open) != 1 {
		t.Fatal("cancelled close fired on a later return")
	}
}

func TestSingleEscapeFromFocusedDocumentReturnsHome(t *testing.T) {
	app, err := NewAppState()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	tt := ui.NewTester(app.View, 1260, 850)
	app.Shell.ShowDesk()
	run(tt, time.Second)
	tt.Type("Keep this text")
	run(tt, 100*time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.Shell.OnDesk() || app.Shell.FieldQuery() != "" {
		t.Fatal("one Escape from focused editor did not return home")
	}
	if len(app.Shell.Open) != 1 || !strings.Contains(pageText(app), "Keep this text") {
		t.Fatal("returning home closed or changed the document")
	}
}
