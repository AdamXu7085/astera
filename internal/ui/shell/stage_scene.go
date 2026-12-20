package shell

// The field is where the window opens and returns. The desk is hidden
// there, expands from the selected sheet's rectangle to fill the window,
// and contracts toward the same place when returning to the field.

// stageLook is how a layer stands in the window: scaled by Scale about its
// centre, its centre moved by Offset, and as bright as Shown.
type stageLook struct {
	Scale, Shown float32
	// Viewport expands independently of the uniform content scale: a
	// wide, short sheet row grows into a full-height editor without reflow.
	Viewport stageSize
	Offset   stagePoint
}

// stagePoint is a place, in DIPs.
type stagePoint struct{ X, Y float32 }

// stageScene is how the field and the desk stand in a window.
type stageScene struct {
	Field, Desk stageLook
	// Upright is how far the desk has come up to be written at, from 0
	// where it rests to 1 filling the window.
	Upright float32
}

// stageAside is how far the field goes left, in parts of the window's width,
// and how much darker, as the desk comes up over it.
type stageAside struct{ Shift, Dim float32 }

// buildStage is the scene in a window w by h looked at from at, the desk
// resting at rest, in the window.
func buildStage(w, h, at float32, rest stageRect, a stageAside) stageScene {
	at = max(0, min(at, 1))
	away := 1 - at
	k := stageLerp(1, rest.W/max(w, 1), away)
	return stageScene{
		Field: stageLook{Scale: 1, Shown: 1 - at*a.Dim, Offset: stagePoint{X: -at * a.Shift * w}},
		Desk: stageLook{
			Scale:    k,
			Viewport: stageSize{W: stageLerp(rest.W, w, at), H: stageLerp(rest.H, h, at)},
			Shown:    1,
			Offset:   stagePoint{X: away * (rest.X + rest.W/2 - w/2), Y: away * (rest.Y + rest.H/2 - h/2)},
		},
		Upright: at,
	}
}
