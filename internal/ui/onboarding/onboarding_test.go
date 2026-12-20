package onboarding

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/app/fonts"
	appsettings "github.com/caelyreth/incipit/internal/app/settings"
	"github.com/caelyreth/incipit/locales"
	"github.com/egoist/mygo/ui"
)

// walkthrough is a walkthrough over a fake host, which records what it is
// asked, in a tester as large as the window opens.
type walkthrough struct {
	*State
	tester   *ui.Tester
	finished []Result
	themes   []appsettings.ThemeChoice
	fail     error
	// holds are the folders that hold a notebook; elsewhere is where the
	// folder picker answers.
	holds     map[string]bool
	elsewhere string
}

func newWalkthrough(t *testing.T, still bool) *walkthrough {
	t.Helper()
	root := filepath.Join(t.TempDir(), "Astera")
	w := &walkthrough{holds: map[string]bool{}, elsewhere: filepath.Join(filepath.Dir(root), "Elsewhere")}
	w.State = New(root, Host{
		Holds:        func(root string) bool { return w.holds[root] },
		ChooseFolder: func(_ string, chosen func(string)) { chosen(w.elsewhere) },
		Appearance:   func(choice appsettings.ThemeChoice) { w.themes = append(w.themes, choice) },
		Finish: func(r Result) error {
			if w.fail != nil {
				return w.fail
			}
			w.finished = append(w.finished, r)
			return nil
		},
	})
	w.tester = ui.NewTesterWith(w.View, 1200, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: still}})
	return w
}

func (w *walkthrough) click(t *testing.T, label string) {
	t.Helper()
	if err := w.tester.Click(label); err != nil {
		t.Fatalf("click %q on %s: %v", label, w.at.name(), err)
	}
	w.tester.Advance(3 * time.Second)
}

// shoot keeps the window's picture in INCIPIT_SHOTS, when set, to look at.
func (w *walkthrough) shoot(t *testing.T, name string) {
	dir := os.Getenv("INCIPIT_SHOTS")
	if dir == "" {
		return
	}
	w.tester.Frame()
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, w.tester.Image()); err != nil {
		t.Fatal(err)
	}
}

func (p page) name() string {
	return [...]string{"welcome", "notebook", "writing", "look", "done", "lost"}[p]
}

// TestWalkthrough goes through every page, choosing on each, and finishes
// with the folder and the choices made, in order, and nothing else.
func TestWalkthrough(t *testing.T) {
	w := newWalkthrough(t, true)
	w.tester.Frame()
	w.shoot(t, "0-welcome")
	w.click(t, locales.OnboardingBegin())
	if w.at != pageNotebook {
		t.Fatalf("Begin went to %s", w.at.name())
	}
	w.click(t, locales.ChooseFolderEllipsis())
	elsewhere := filepath.Join(filepath.Dir(w.defaultRoot), "Elsewhere")
	if w.Root() != elsewhere {
		t.Fatalf("root %q after choosing; want %q", w.Root(), elsewhere)
	}
	w.shoot(t, "1-notebook")
	w.click(t, locales.OnboardingContinue())
	w.click(t, locales.OnboardingMarksHidden())
	w.click(t, locales.OnboardingPairsOpen())
	w.shoot(t, "2-writing")
	w.click(t, locales.OnboardingContinue())
	w.click(t, locales.ThemeStarfield())
	w.click(t, locales.StyleSans())
	w.shoot(t, "3-look")
	w.click(t, locales.OnboardingContinue())
	if w.at != pageDone {
		t.Fatalf("Look went on to %s, want done (no menus page)", w.at.name())
	}
	w.shoot(t, "4-done")
	w.click(t, locales.OnboardingStart())
	if len(w.finished) != 1 {
		t.Fatalf("finished %d times", len(w.finished))
	}
	got := w.finished[0]
	if got.Root != elsewhere {
		t.Errorf("finished in %q, want %q", got.Root, elsewhere)
	}
	want := []appsettings.Change{
		appsettings.SetOption("notation.reveal", "hidden"),
		appsettings.SetOption("pairs.autoClose", false),
		appsettings.NewAppearanceChange(appsettings.AppearanceChange{Kind: appsettings.SetTheme, Theme: uint8(appsettings.Starfield)}),
		appsettings.NewAppearanceChange(appsettings.AppearanceChange{Kind: appsettings.SetTypeface, Typeface: fonts.Sans}),
	}
	if len(got.Changes) != len(want) {
		t.Fatalf("changes %+v, want %+v", got.Changes, want)
	}
	for i := range want {
		if got.Changes[i] != want[i] {
			t.Errorf("change %d = %+v, want %+v", i, got.Changes[i], want[i])
		}
	}
	if len(w.themes) != 1 || w.themes[0] != appsettings.Starfield {
		t.Errorf("the window's chrome was moved to %v, want Starfield alone", w.themes)
	}
	// The settings record takes every change.
	state := appsettings.DefaultState()
	for _, change := range got.Changes {
		if _, err := state.Apply(change); err != nil {
			t.Errorf("apply %+v: %v", change, err)
		}
	}
}

// TestChoosingAgainKeepsTheLast keeps one change of a thing chosen twice,
// the last, where it was last chosen.
func TestChoosingAgainKeepsTheLast(t *testing.T) {
	w := newWalkthrough(t, true)
	w.click(t, locales.OnboardingBegin())
	w.click(t, locales.OnboardingContinue())
	w.click(t, locales.OnboardingSymbolsOff())
	w.click(t, locales.OnboardingMarksHidden())
	w.click(t, locales.OnboardingSymbolsOn())
	got := w.Result().Changes
	if len(got) != 2 || got[0].Option != "notation.reveal" || got[1].Option != "typography.symbols" || got[1].OptionValue != true {
		t.Fatalf("changes %+v; want marks, then symbols on", got)
	}
}

func TestFailureStays(t *testing.T) {
	w := newWalkthrough(t, true)
	w.fail = errors.New("the folder is read-only")
	w.at = pageDone
	w.tester.Frame()
	w.click(t, locales.OnboardingStart())
	if w.at != pageDone || !w.tester.HasText("the folder is read-only") {
		t.Fatalf("a failure to open left %s, its reason shown: %v", w.at.name(), w.tester.HasText("the folder is read-only"))
	}
	w.shoot(t, "6-failure")
	w.tester.Key(0, ui.KeyEscape)
	w.tester.Frame()
	if w.at != pageLook {
		t.Fatalf("Escape from the last page went to %s", w.at.name())
	}
}

// TestMotion plays every page through its entrance, the tide and the
// showcases running.
func TestMotion(t *testing.T) {
	w := newWalkthrough(t, false)
	for _, label := range []string{locales.OnboardingBegin(), locales.OnboardingContinue(), locales.OnboardingContinue(),
		locales.OnboardingContinue()} {
		w.tester.Advance(120 * time.Millisecond)
		w.tester.Frame()
		w.click(t, label)
	}
	if w.at != pageDone {
		t.Fatalf("ended on %s", w.at.name())
	}
}

func TestLostNotebook(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "Notes")
	w := newWalkthrough(t, true)
	w.Lost(Lost{Root: gone})
	w.tester.Frame()
	w.shoot(t, "lost")
	if w.at != pageLost {
		t.Fatalf("began on %s", w.at.name())
	}
	if _, ok := w.tester.Find(locales.OnboardingContinue()); ok {
		t.Error("the lost page shows the way on")
	}
	w.click(t, locales.OnboardingLostLookAgain())
	if len(w.finished) != 0 || w.lostNote != locales.OnboardingLostStill() {
		t.Fatalf("looking again at nothing: finished %v, note %q", w.finished, w.lostNote)
	}
	w.click(t, locales.ChooseFolderEllipsis())
	if len(w.finished) != 0 || w.lostNote != locales.OnboardingLostNotThere("Elsewhere") {
		t.Fatalf("choosing a folder with no notebook: finished %v, note %q", w.finished, w.lostNote)
	}
	w.shoot(t, "lost-not-there")
	w.holds[w.elsewhere] = true
	w.click(t, locales.ChooseFolderEllipsis())
	if len(w.finished) != 1 || w.finished[0].Root != w.elsewhere || len(w.finished[0].Changes) != 0 {
		t.Fatalf("found elsewhere: finished %+v, want %q as it is", w.finished, w.elsewhere)
	}

	again := newWalkthrough(t, true)
	again.Lost(Lost{Root: gone})
	again.tester.Frame()
	again.holds[gone] = true
	again.click(t, locales.OnboardingLostLookAgain())
	if len(again.finished) != 1 || again.finished[0].Root != gone {
		t.Fatalf("found where it was: finished %+v", again.finished)
	}

	anew := newWalkthrough(t, true)
	anew.Lost(Lost{Root: gone})
	anew.tester.Frame()
	anew.click(t, locales.OnboardingLostNew())
	if anew.at != pageWelcome || len(anew.finished) != 0 {
		t.Fatalf("beginning anew went to %s, finished %v", anew.at.name(), anew.finished)
	}
	anew.click(t, locales.OnboardingBegin())
	if _, ok := anew.tester.Find(locales.OnboardingStep("1", "4")); !ok || anew.Root() != anew.defaultRoot {
		t.Errorf("after the cover: not counted from 1 of 4, or the folder offered is %q", anew.Root())
	}
}

// TestLostNotebookThatWouldNotOpen says why, and looks again.
func TestLostNotebookThatWouldNotOpen(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Notes")
	w := newWalkthrough(t, true)
	w.Lost(Lost{Root: root, Reason: "database disk image is malformed"})
	w.holds[root] = true
	w.tester.Frame()
	w.shoot(t, "lost-failed")
	if _, ok := w.tester.Find("database disk image is malformed"); !ok {
		t.Error("the reason is not shown")
	}
	w.fail = errors.New("still malformed")
	w.click(t, locales.OnboardingLostLookAgain())
	if w.lost.Reason != "still malformed" || w.at != pageLost {
		t.Errorf("a second failure: reason %q on %s", w.lost.Reason, w.at.name())
	}
}

func TestLostNotebookOffersRestoreBackupAndGuardsFinish(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Notes")
	w := newWalkthrough(t, true)
	var restoreCalls int
	restoreResult := false
	var restoreErr error
	w.Host.Backups = func(r string) []Backup {
		if r != root {
			return nil
		}
		return []Backup{{Path: filepath.Join(root, "Backups", "b1.db"), Date: "Today, 9:00 AM", Size: "12 KB"}}
	}
	w.Host.RestoreBackup = func(r string, b Backup, done func(bool, error)) {
		restoreCalls++
		done(restoreResult, restoreErr)
	}

	w.Lost(Lost{Root: root, Reason: "corrupt"})
	w.tester.Frame()
	if _, ok := w.tester.Find(locales.RestoreBackupButton()); !ok {
		t.Fatalf("missing %q button when backups exist", locales.RestoreBackupButton())
	}

	// Canceling restore keeps user on Lost screen cleanly.
	w.click(t, locales.RestoreBackupButton())
	if restoreCalls != 1 || len(w.finished) != 0 || w.at != pageLost || w.finishing {
		t.Fatalf("after cancel: calls=%d finished=%d at=%s finishing=%v", restoreCalls, len(w.finished), w.at.name(), w.finishing)
	}

	// Confirming restore reopens notebook automatically.
	restoreResult = true
	w.click(t, locales.RestoreBackupButton())
	if restoreCalls != 2 || len(w.finished) != 1 || w.finished[0].Root != root {
		t.Fatalf("after confirm: calls=%d finished=%+v", restoreCalls, w.finished)
	}

	// Guard against duplicate finish while already finishing.
	w.finishing = true
	w.at = pageDone
	w.tester.Frame()
	if _, ok := w.tester.Find(locales.OnboardingOpening()); !ok {
		t.Fatalf("expected busy label %q when finishing", locales.OnboardingOpening())
	}
	w.finish()
	if len(w.finished) != 1 {
		t.Fatalf("duplicate finish fired: %+v", w.finished)
	}

	// FinishAsync holds s.finishing true until completion callback runs.
	asyncDone := make(chan func(error), 1)
	asyncState := New(filepath.Join(t.TempDir(), "Notes"), Host{
		Holds:       func(string) bool { return false },
		FinishAsync: func(_ Result, done func(error)) { asyncDone <- done },
	})
	asyncState.at = pageDone
	asyncState.finish()
	if !asyncState.finishing {
		t.Fatal("expected finishing=true while FinishAsync is in flight")
	}
	asyncState.finish()
	select {
	case cb := <-asyncDone:
		cb(errors.New("open failed"))
	default:
		t.Fatal("FinishAsync was not called")
	}
	if asyncState.finishing || asyncState.failure != "open failed" {
		t.Fatalf("after async callback: finishing=%v failure=%q", asyncState.finishing, asyncState.failure)
	}
}

func TestNotebookAndLostFolderBoundsStayWithinCard(t *testing.T) {
	longRoot := filepath.Join(t.TempDir(), "VeryLongUnbrokenNotebookFolderNameForBoundsTesting")
	w := newWalkthrough(t, true)
	w.root = longRoot
	w.at = pageNotebook
	w.tester.Frame()

	chooseBtn, ok := w.tester.Find(locales.ChooseFolderEllipsis())
	if !ok {
		t.Fatal("missing Choose Folder button on notebook page")
	}
	pathRect, ok := w.tester.Find(shortPath(longRoot))
	if !ok {
		t.Fatal("missing path text on notebook page")
	}
	if pathRect.W <= 0 || pathRect.X < chooseBtn.X {
		t.Fatalf("notebook path rect %+v misaligned vs button %+v", pathRect, chooseBtn)
	}
	if defBtn, ok := w.tester.Find(locales.OnboardingNotebookDefault()); !ok || defBtn.X+defBtn.W > 1200 {
		t.Fatalf("default folder button rect = %+v (ok=%v)", defBtn, ok)
	}

	lost := newWalkthrough(t, true)
	lost.Host.Backups = func(string) []Backup {
		return []Backup{{Path: "/tmp/b.db", Date: "Today", Size: "12 KB"}}
	}
	lost.Host.RestoreBackup = func(string, Backup, func(bool, error)) {}
	lost.Lost(Lost{Root: longRoot, Reason: "database disk image is malformed with a long explanation"})
	lost.tester.Frame()

	beginBtn, ok := lost.tester.Find(locales.OnboardingLostNew())
	if !ok {
		t.Fatal("missing Start a New Notebook button")
	}
	lookBtn, ok := lost.tester.Find(locales.OnboardingLostLookAgain())
	if !ok {
		t.Fatal("missing Look Again button")
	}
	// Lost column is centered with width 560 inside 1200px viewport: [320, 880].
	if beginBtn.X+beginBtn.W > lookBtn.X+lostMeasure+1 {
		t.Fatalf("lost buttons overflow 560px column: look=%+v begin=%+v", lookBtn, beginBtn)
	}
}

// TestDefaultsAreLatteSerifAndDrawnMenus pins the walkthrough's starting
// values: the light Catppuccin Latte appearance (so the whole flow renders
// in Latte), serif prose, Astera's drawn menus, and no change recorded for
// any of them, so an existing notebook keeps its own settings.
func TestDefaultsAreLatteSerifAndDrawnMenus(t *testing.T) {
	w := newWalkthrough(t, true)
	appearance := w.values.Appearance
	if appearance.Appearance != appsettings.Daybreak {
		t.Errorf("default appearance %v, want the light choice", appearance.Appearance)
	}
	if got := appearance.ResolvedDarkTheme(); got != "nord" {
		t.Errorf("default dark palette %q, want nord", got)
	}
	if got := appearance.ResolvedLightTheme(); got != "catppuccin-latte" {
		t.Errorf("default light palette %q, want catppuccin-latte", got)
	}
	if appearance.Typeface != fonts.Serif {
		t.Errorf("default typeface %v, want serif", appearance.Typeface)
	}
	if !appearance.DrawnMenus {
		t.Error("drawn menus are not the default")
	}
	if len(w.Result().Changes) != 0 {
		t.Errorf("untouched defaults recorded changes %+v", w.Result().Changes)
	}
	if w.settings().Semantic().Dark {
		t.Error("the walkthrough does not render light by default")
	}
}

// TestPagesAndSummaryHaveNoMenusPage pins the flow: cover, then the four
// counted pages, and a summary with no menus line.
func TestPagesAndSummaryHaveNoMenusPage(t *testing.T) {
	w := newWalkthrough(t, true)
	want := []page{pageWelcome, pageNotebook, pageWriting, pageLook, pageDone}
	got := w.pages()
	if len(got) != len(want) {
		t.Fatalf("pages %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pages %v, want %v", got, want)
		}
	}
	if counted := w.counted(); len(counted) != 4 {
		t.Errorf("counted pages %v, want 4", counted)
	}
	for _, line := range w.summary() {
		if line[0] == locales.Menus() {
			t.Errorf("summary still has a menus line: %v", line)
		}
	}
}
