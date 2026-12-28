// zainium-guide is the Zainium Guide: how to use Zainium OS, as a small book with every
// command ready to copy.
package main

import (
	"log"
	"os"
	"path/filepath"

	"gioui.org/app"
	"gioui.org/unit"

	"github.com/Zainium-Dynamics/zainium-guide/internal/guide"
)

const composeDir = "/overlayer/syshub/share/X11/locale"

// Gio's Wayland backend refuses to start without an XKB compose table; Zainium may ship none.
func ensureCompose() {
	if os.Getenv("XCOMPOSEFILE") != "" {
		return
	}
	if _, err := os.Stat(filepath.Join(composeDir, "compose.dir")); err == nil {
		return
	}
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	f := filepath.Join(dir, "zainium-guide.XCompose")
	if err := os.WriteFile(f, []byte("# no compose sequences\n"), 0o600); err == nil {
		os.Setenv("XCOMPOSEFILE", f)
	}
}

func main() {
	ensureCompose()
	app.ID = "tech.zainiumdynamics.Guide"
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("Zainium Guide"),
			app.Size(unit.Dp(1100), unit.Dp(740)),
			app.MinSize(unit.Dp(760), unit.Dp(520)),
			app.Decorated(true), // let COSMIC decorate the window, like its own apps (one title bar, not two)
		)
		if err := guide.Run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}
