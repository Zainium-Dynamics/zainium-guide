// guide-shot renders chapters of the guide to PNG files without a window, to check the design:
//
//	guide-shot <out-dir>     → <out-dir>/{dark,light}-<chapter>.png
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/Zainium-Dynamics/zainium-guide/internal/guide"
)

func main() {
	out := os.Args[1]
	const w, h = 1280, 820
	win, err := headless.NewWindow(w, h)
	if err != nil {
		log.Fatal(err)
	}
	defer win.Release()
	for _, dark := range []bool{true, false} {
		for _, ch := range []int{0, 3, 4, 7, 9} {
			a := guide.New(nil, dark)
			a.Chapter = ch
			var ops op.Ops
			var r input.Router
			gtx := layout.Context{Ops: &ops, Now: time.Now(), Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(w, h))}
			a.Layout(gtx)
			if err := win.Frame(&ops); err != nil {
				log.Fatal(err)
			}
			img := image.NewRGBA(image.Rect(0, 0, w, h))
			if err := win.Screenshot(img); err != nil {
				log.Fatal(err)
			}
			mode := "light"
			if dark {
				mode = "dark"
			}
			f, _ := os.Create(filepath.Join(out, fmt.Sprintf("%s-%d.png", mode, ch+1)))
			png.Encode(f, img)
			f.Close()
		}
	}
}
