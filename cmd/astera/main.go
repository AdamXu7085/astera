package main

// The app icon is Astera's own Icon Composer document (Icon/Astera.icon
// at the project root, outside this module); the macOS build scripts
// compile it with actool. The star-trail layers the welcome cover draws
// live in assets/astera-*.svg.

import (
	"cmp"
	"fmt"
	"os"

	"github.com/caelyreth/incipit/internal/app/manifest"
	"github.com/caelyreth/incipit/internal/ui/window"
	"github.com/egoist/mygo"
)

func main() {
	mygo.App.SetName("Astera")
	// The version is mygo.json's, which a packaged build carries; a build
	// of go run has none.
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println(cmp.Or(mygo.App.Version(), "dev"))
		return
	}
	// A development build checks what the editor's rewrites declare.
	manifest.Checked = mygo.IsDev()
	window.MustRun()
}
