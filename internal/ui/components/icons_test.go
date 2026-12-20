package components

import "testing"

func TestSourceIconsLoadAtOneOpticalSize(t *testing.T) {
	seen := make(map[any]IconName, len(AllIcons))
	for _, name := range AllIcons {
		icon := name.SVG()
		if icon == nil {
			t.Fatalf("%s did not load", name)
		}
		if width, height := icon.Size(); width != 24 || height != 24 {
			t.Fatalf("%s size = %vx%v", name, width, height)
		}
		if previous, duplicate := seen[icon]; duplicate {
			t.Fatalf("%s and %s share one SVG", previous, name)
		}
		seen[icon] = name
	}
}

// A menu is words first: only the trash and export keep an icon beside
// theirs, every other row stands as words alone.
func TestMenuIconsAreKeptOnlyForTrashAndExport(t *testing.T) {
	for _, name := range AllIcons {
		want := name == IconTrash || name == IconExport
		if got := menuIconKept(name); got != want {
			t.Fatalf("menuIconKept(%s) = %v, want %v", name, got, want)
		}
	}
	if menuIconKept("") {
		t.Fatal("an empty icon was kept")
	}
}

func TestGroupIconsLoad(t *testing.T) {
	for _, name := range GroupIcons {
		if icon := name.SVG(); icon == nil {
			t.Fatalf("%s did not load", name)
		}
	}
}
