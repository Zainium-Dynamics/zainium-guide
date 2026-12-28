package guide

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"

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

// Palette is one look of the guide: light or dark.
type Palette struct {
	Bg, Side, Title     color.NRGBA // page, sidebar, title bar
	Card, CardHov, Code color.NRGBA // boxes, hover, command background
	Sel, SelEdge        color.NRGBA // selected chapter
	Border, Text, Dim   color.NRGBA
	Accent, OnAccent    color.NRGBA
	CodeText            color.NRGBA
	TipBg, TipEdge      color.NRGBA
	Close, Error        color.NRGBA
}

// Dark follows COSMIC's dark theme.
var Dark = Palette{
	Bg: rgb(0x1b1b1d), Side: rgb(0x151517), Title: rgb(0x111113),
	Card: rgb(0x242427), CardHov: rgb(0x2e2e32), Code: rgb(0x111214),
	Sel: rgb(0x1d3349), SelEdge: rgb(0x5ab0f6),
	Border: rgb(0x34343a), Text: rgb(0xececee), Dim: rgb(0x9a9aa2),
	Accent: rgb(0x5ab0f6), OnAccent: rgb(0x0b1722),
	CodeText: rgb(0x8fd1ff),
	TipBg:    rgb(0x172a20), TipEdge: rgb(0x5fcf86),
	Close: rgb(0xc42b1c), Error: rgb(0xff6b6b),
}

// Light follows COSMIC's light theme.
var Light = Palette{
	Bg: rgb(0xfafafa), Side: rgb(0xf0f0f2), Title: rgb(0xe8e8eb),
	Card: rgb(0xffffff), CardHov: rgb(0xe6e6ea), Code: rgb(0xf3f4f6),
	Sel: rgb(0xdcebfb), SelEdge: rgb(0x1f6fbf),
	Border: rgb(0xdadade), Text: rgb(0x1b1b1d), Dim: rgb(0x5f5f68),
	Accent: rgb(0x1f6fbf), OnAccent: rgb(0xffffff),
	CodeText: rgb(0x0d5aa7),
	TipBg:    rgb(0xe8f6ec), TipEdge: rgb(0x2e9a55),
	Close: rgb(0xc42b1c), Error: rgb(0xc62828),
}

// Make the large surfaces slightly see-through, so COSMIC's frosted glass shows behind the window.
// Text, cards and command boxes stay opaque, so nothing is harder to read.
func init() {
	for _, p := range []*Palette{&Dark, &Light} {
		p.Bg.A = 0xe6
		p.Side.A = 0xe6
	}
}

// systemIsDark reads COSMIC's choice; without it the guide is dark, like the default desktop.
func systemIsDark() bool {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	b, err := os.ReadFile(filepath.Join(dir, "cosmic/com.system76.CosmicTheme.Mode/v1/is_dark"))
	if err != nil {
		return true
	}
	return strings.TrimSpace(string(b)) != "false"
}

// blend mixes b into a by t (0..1).
func blend(a, b color.NRGBA, t float32) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(float32(x)*(1-t) + float32(y)*t) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 0xff}
}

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

// bar paints a vertical strip of the given width on the left of the content's height.
func bar(gtx layout.Context, c color.NRGBA, width unit.Dp, height int) {
	paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rect(0, 0, gtx.Dp(width), height), gtx.Dp(width)/2).Op(gtx.Ops))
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

func iconAt(gtx layout.Context, ic *widget.Icon, c color.NRGBA, size unit.Dp) layout.Dimensions {
	s := gtx.Dp(size)
	gtx.Constraints = layout.Exact(image.Pt(s, s))
	return ic.Layout(gtx, c)
}
