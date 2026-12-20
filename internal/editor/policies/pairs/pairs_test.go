package pairs

import (
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/editor/doc"
	"github.com/caelyreth/incipit/internal/editor/engine"
	"github.com/caelyreth/incipit/internal/editor/policies/core"
	"github.com/caelyreth/incipit/internal/editor/policies/navigation"
	"github.com/caelyreth/incipit/internal/editor/policy"
	"github.com/caelyreth/incipit/internal/editor/profile"
	"github.com/caelyreth/incipit/internal/editor/vocab"
)

type harness struct {
	t   *testing.T
	e   *engine.Engine
	now time.Time
}

func newHarness(t *testing.T, values policy.Values) *harness {
	t.Helper()
	prog, err := policy.Compile(policy.Manifest{Profile: profile.Profile,
		Enabled: []*policy.Policy{core.Policy, Policy, navigation.Policy},
		Strict:  true,
	}, values)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := profile.EmptyPage(1, 99, doc.NewInterner())
	if err != nil {
		t.Fatal(err)
	}
	e := engine.New(snap, prog, engine.Options{Trace: true})
	e.OpenView(1)
	return &harness{t: t, e: e, now: time.Unix(1000, 0)}
}

func (h *harness) do(in vocab.Input) {
	h.t.Helper()
	h.now = h.now.Add(100 * time.Millisecond)
	in.At = h.now
	if _, err := h.e.Do(1, in); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) typeText(text string) {
	h.t.Helper()
	for _, r := range text {
		h.do(vocab.Input{Intent: vocab.Type{Text: string(r)}})
	}
}

func (h *harness) text() string {
	h.t.Helper()
	ref, ok := vocab.FirstTextSlot(h.e.Snapshot().Root())
	if !ok {
		h.t.Fatal("no text slot")
	}
	n, ok := h.e.Snapshot().Node(ref.Node)
	if !ok {
		h.t.Fatal("no paragraph")
	}
	return n.Text()
}

func (h *harness) want(text string) {
	h.t.Helper()
	if got := h.text(); got != text {
		h.t.Fatalf("text = %q, want %q", got, text)
	}
}

func (h *harness) caret() int {
	h.t.Helper()
	v, ok := h.e.View(1)
	if !ok {
		h.t.Fatal("no view")
	}
	return v.Selection.Head.Pos.Offset
}

func (h *harness) wantCaret(offset int) {
	h.t.Helper()
	if got := h.caret(); got != offset {
		h.t.Fatalf("caret offset = %d, want %d (text %q)", got, offset, h.text())
	}
}

// A ” with no unmatched “ before it is the opener an alternating IME
// meant: it opens a pair and leaves the caret between the quotes.
func TestClosingQuoteWithNoOpenerOpensPair(t *testing.T) {
	h := newHarness(t, nil)
	h.typeText("他说”")
	h.want("他说“”")
	h.wantCaret(len("他说“"))

	// A balanced pair before it changes nothing: the next ” opens anew.
	h.typeText("你好”")
	h.want("他说“你好”")
	h.typeText("她说”")
	h.want("他说“你好”她说“”")
	h.wantCaret(len("他说“你好”她说“"))
}

// With an unmatched “ before it, ” is a genuine closer and is typed as
// one, however the opener got there.
func TestClosingQuoteWithUnmatchedOpenerCloses(t *testing.T) {
	h := newHarness(t, policy.Values{"pairs.autoClose": false})
	h.typeText("“你好”")
	h.want("“你好”")
	h.wantCaret(len("“你好”"))
}

// Typing ” at an auto-closed pair's inner end steps over the closer
// already there; correction never intercepts it.
func TestClosingQuoteOvertypesAutoClosedPair(t *testing.T) {
	h := newHarness(t, nil)
	h.typeText("“你好”")
	h.want("“你好”")
	h.wantCaret(len("“你好”"))
}

// With the setting off, a lone ” is plain text again.
func TestQuoteDirectionCanBeOff(t *testing.T) {
	h := newHarness(t, policy.Values{"pairs.quoteDirection": false})
	h.typeText("他说”")
	h.want("他说”")
}

// With auto-close off, a corrected ” behaves as typing “ does: the
// opener alone.
func TestCorrectedQuoteWithoutAutoCloseInsertsOpener(t *testing.T) {
	h := newHarness(t, policy.Values{"pairs.autoClose": false})
	h.typeText("他说”")
	h.want("他说“")
	h.wantCaret(len("他说“"))
}

// A selection is wrapped by a corrected ”, as by “.
func TestCorrectedQuoteWrapsSelection(t *testing.T) {
	h := newHarness(t, nil)
	h.typeText("你好")
	h.do(vocab.Input{Intent: vocab.Move{Unit: vocab.ByGrapheme, Dir: vocab.Backward, Extend: true}})
	h.do(vocab.Input{Intent: vocab.Move{Unit: vocab.ByGrapheme, Dir: vocab.Backward, Extend: true}})
	h.typeText("”")
	h.want("“你好”")
}

// Other closers are not corrected: 」 and ） typed alone stay literal,
// and 「 still pairs as before.
func TestOtherClosersAreNotCorrected(t *testing.T) {
	h := newHarness(t, nil)
	h.typeText("」")
	h.want("」")

	h = newHarness(t, nil)
	h.typeText("）")
	h.want("）")

	h = newHarness(t, nil)
	h.typeText("「")
	h.want("「」")
	h.wantCaret(len("「"))
}
