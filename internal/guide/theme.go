package guide

import (
	"image"
	"image/color"
	"os"
	"path/filepath"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// The same dark COSMIC-style palette as the installer.
var (
	colBg      = rgb(0x1b1b1b)
	colSide    = rgb(0x202020)
	colCard    = rgb(0x2a2a2a)
	colCardHov = rgb(0x333333)
	colSel     = rgb(0x203a52)
	colBorder  = rgb(0x3a3a3a)
	colText    = rgb(0xececec)
	colDim     = rgb(0xa3a3a3)
	colAccent  = rgb(0x5ab0f6)
	colOnAcc   = rgb(0x0d1b26)
	colTip     = rgb(0x1f2e24)
	colTipEdge = rgb(0x63d489)
	colTitle   = rgb(0x141414)
)

func rgb(c uint32) color.NRGBA {
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 0xff}
}

const fontDir = "/overlayer/syshub/share/fonts"

// mono is the typeface of commands.
const mono = font.Typeface("Go Mono")

// newTheme uses the desktop's Noto Sans when present, Go fonts otherwise (Go Mono for commands).
func newTheme() *material.Theme {
	var faces []font.FontFace
	for _, f := range []string{"noto/NotoSans-Regular.ttf", "noto/NotoSans-Bold.ttf", "noto/NotoSans-Italic.ttf"} {
		b, err := os.ReadFile(filepath.Join(fontDir, f))
		if err != nil {
			continue
		}
		if fs, err := opentype.ParseCollection(b); err == nil {
			faces = append(faces, fs...)
		}
	}
	faces = append(faces, gofont.Collection()...)
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(faces))
	th.Palette = material.Palette{Bg: colBg, Fg: colText, ContrastBg: colAccent, ContrastFg: colOnAcc}
	th.TextSize = 15
	return th
}

func label(th *material.Theme, size unit.Sp, txt string, c color.NRGBA, weight font.Weight) material.LabelStyle {
	l := material.Label(th, size, txt)
	l.Color = c
	l.Font.Weight = weight
	return l
}

// background draws content on a rounded colored box.
func background(gtx layout.Context, c color.NRGBA, radius unit.Dp, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	dims := w(gtx)
	call := m.Stop()
	paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(radius)).Op(gtx.Ops))
	call.Add(gtx.Ops)
	return dims
}

// fill paints the whole area given by the constraints.
func fill(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: gtx.Constraints.Max}.Op())
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

func border(gtx layout.Context, c color.NRGBA, radius unit.Dp, w layout.Widget) layout.Dimensions {
	return widget.Border{Color: c, CornerRadius: radius, Width: unit.Dp(1)}.Layout(gtx, w)
}

func vspace(d unit.Dp) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(0, gtx.Dp(d))}
	})
}

func hspace(d unit.Dp) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Dp(d), 0)}
	})
}

func drawImage(gtx layout.Context, img paint.ImageOp, size unit.Dp) layout.Dimensions {
	s := gtx.Dp(size)
	gtx.Constraints = layout.Exact(image.Pt(s, s))
	return widget.Image{Src: img, Fit: widget.Contain, Position: layout.Center}.Layout(gtx)
}
