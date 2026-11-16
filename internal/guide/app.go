// Package guide is the Zainium Guide: a small book about using Zainium OS, with every command
// ready to copy and buttons that open the apps it talks about.
package guide

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Zainium-Dynamics/zainium-guide/assets"
	"github.com/Zainium-Dynamics/zainium-guide/internal/openurl"
)

// App is the guide's state.
type App struct {
	w    *app.Window // nil when rendering an image (cmd/guide-shot)
	th   *material.Theme
	c    Palette
	dark bool
	deco widget.Decorations
	logo paint.ImageOp

	Chapter   int
	chapters  []widget.Clickable
	sideList  widget.List
	pageList  widget.List
	prev      widget.Clickable
	next      widget.Clickable
	mode      widget.Clickable
	buttons   map[*Block]*widget.Clickable
	copied    *Block
	copiedAt  time.Time
	openError string
}

var (
	icClose    = mustIcon(icons.NavigationClose)
	icMinimize = mustIcon(icons.ContentRemove)
	icMaximize = mustIcon(icons.ImageCropSquare)
	icCopy     = mustIcon(icons.ContentContentCopy)
	icDone     = mustIcon(icons.ActionCheckCircle)
	icOpen     = mustIcon(icons.ActionOpenInNew)
	icTip      = mustIcon(icons.ActionLightbulbOutline)
	icMoon     = mustIcon(icons.ImageBrightness3)
	icSun      = mustIcon(icons.ImageBrightness7)
	icPrev     = mustIcon(icons.NavigationChevronLeft)
	icNext     = mustIcon(icons.NavigationChevronRight)
)

func mustIcon(data []byte) *widget.Icon {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return ic
}

func decodePNG(b []byte) paint.ImageOp {
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return paint.NewImageOp(image.NewNRGBA(image.Rect(0, 0, 1, 1)))
	}
	return paint.NewImageOp(img)
}

// New makes the guide; dark picks the palette (Run follows the desktop's choice).
func New(w *app.Window, dark bool) *App {
	a := &App{w: w, th: newTheme(), buttons: map[*Block]*widget.Clickable{}}
	a.setDark(dark)
	a.logo = decodePNG(assets.LogoSmall)
	a.chapters = make([]widget.Clickable, len(Book))
	a.sideList.Axis = layout.Vertical
	a.pageList.Axis = layout.Vertical
	return a
}

func (a *App) setDark(dark bool) {
	a.dark = dark
	a.c = Light
	if dark {
		a.c = Dark
	}
	a.th.Palette = material.Palette{Bg: a.c.Bg, Fg: a.c.Text, ContrastBg: a.c.Accent, ContrastFg: a.c.OnAccent}
}

// Run shows the guide until the window is closed.
func Run(w *app.Window) error {
	a := New(w, systemIsDark())
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.ConfigEvent:
			a.deco.Maximized = e.Config.Mode == app.Maximized
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			a.Layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (a *App) invalidate() {
	if a.w != nil {
		a.w.Invalidate()
	}
}

func (a *App) button(b *Block) *widget.Clickable {
	c, ok := a.buttons[b]
	if !ok {
		c = new(widget.Clickable)
		a.buttons[b] = c
	}
	return c
}

func (a *App) show(i int) {
	if i < 0 || i >= len(Book) || i == a.Chapter {
		return
	}
	a.Chapter = i
	a.pageList.Position = layout.Position{}
	a.openError = ""
}

// Layout draws the whole window.
func (a *App) Layout(gtx layout.Context) {
	for i := range a.chapters {
		if a.chapters[i].Clicked(gtx) {
			a.show(i)
		}
	}
	if a.prev.Clicked(gtx) {
		a.show(a.Chapter - 1)
	}
	if a.next.Clicked(gtx) {
		a.show(a.Chapter + 1)
	}
	if a.mode.Clicked(gtx) {
		a.setDark(!a.dark)
	}
	fill(gtx, a.c.Bg)
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.titleBar),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(a.sidebar),
				layout.Flexed(1, a.page),
			)
		}),
	)
}

// titleBar draws the window's own decorations (COSMIC gives Gio none) and the light/dark switch.
func (a *App) titleBar(gtx layout.Context) layout.Dimensions {
	if act := a.deco.Update(gtx); act != 0 && a.w != nil {
		a.w.Perform(act)
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return background(gtx, a.c.Title, 0, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return a.deco.LayoutMove(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Top: 9, Bottom: 9, Left: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawImage(gtx, a.logo, 18) }),
							hspace(9),
							layout.Rigid(label(a.th, 13, "Zainium Guide", a.c.Text, font.SemiBold).Layout),
						)
					})
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				ic := icMoon
				if a.dark {
					ic = icSun
				}
				return a.iconButton(gtx, &a.mode, ic, a.c.Title)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.winButton(gtx, system.ActionMinimize, icMinimize) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.winButton(gtx, system.ActionMaximize, icMaximize) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.winButton(gtx, system.ActionClose, icClose) }),
		)
	})
}

func (a *App) iconButton(gtx layout.Context, c *widget.Clickable, ic *widget.Icon, bg0 color.NRGBA) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg := bg0
		if c.Hovered() {
			bg = a.c.CardHov
		}
		return background(gtx, bg, 0, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 9, Bottom: 9, Left: 13, Right: 13}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return iconAt(gtx, ic, a.c.Text, 17)
			})
		})
	})
}

func (a *App) winButton(gtx layout.Context, act system.Action, ic *widget.Icon) layout.Dimensions {
	c := a.deco.Clickable(act)
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg, fg := a.c.Title, a.c.Text
		if c.Hovered() {
			bg = a.c.CardHov
			if act == system.ActionClose {
				bg, fg = a.c.Close, rgb(0xffffff)
			}
		}
		return background(gtx, bg, 0, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 9, Bottom: 9, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return iconAt(gtx, ic, fg, 17)
			})
		})
	})
}

// sidebar: the book's title, then the chapters with their numbers.
func (a *App) sidebar(gtx layout.Context) layout.Dimensions {
	w := gtx.Dp(286)
	gtx.Constraints = layout.Exact(image.Pt(w, gtx.Constraints.Max.Y))
	fill(gtx, a.c.Side)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 22, Bottom: 14, Left: 20, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(label(a.th, 20, "Zainium Guide", a.c.Text, font.Bold).Layout),
					vspace(3),
					layout.Rigid(label(a.th, 13, "Everything you need to start", a.c.Dim, font.Normal).Layout),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 10, Right: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return material.List(a.th, &a.sideList).Layout(gtx, len(Book), a.chapterItem)
			})
		}),
	)
}

func (a *App) chapterItem(gtx layout.Context, i int) layout.Dimensions {
	c := &a.chapters[i]
	sel := i == a.Chapter
	return layout.Inset{Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			bg := a.c.Side
			switch {
			case sel:
				bg = a.c.Sel
			case c.Hovered():
				bg = a.c.CardHov
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return background(gtx, bg, 10, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Top: 9, Bottom: 9, Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.number(gtx, i+1, sel) }),
						hspace(11),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(label(a.th, 14, Book[i].Title, a.c.Text, font.SemiBold).Layout),
								vspace(1),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									l := label(a.th, 12, Book[i].Short, a.c.Dim, font.Normal)
									l.MaxLines = 1
									return l.Layout(gtx)
								}),
							)
						}),
					)
				})
			})
		})
	})
}

// number draws a chapter number in a small circle.
func (a *App) number(gtx layout.Context, n int, sel bool) layout.Dimensions {
	s := gtx.Dp(26)
	bg, fg := a.c.Card, a.c.Dim
	if sel {
		bg, fg = a.c.Accent, a.c.OnAccent
	}
	paint.FillShape(gtx.Ops, bg, clip.Ellipse{Max: image.Pt(s, s)}.Op(gtx.Ops))
	gtx.Constraints = layout.Exact(image.Pt(s, s))
	return layout.Center.Layout(gtx, label(a.th, 12, strconv.Itoa(n), fg, font.Bold).Layout)
}

// page shows the current chapter, centered at a readable width.
func (a *App) page(gtx layout.Context) layout.Dimensions {
	ch := &Book[a.Chapter]
	items := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 6}.Layout(gtx, label(a.th, 12, "CHAPTER "+strconv.Itoa(a.Chapter+1)+" OF "+strconv.Itoa(len(Book)), a.c.Accent, font.Bold).Layout)
		},
		func(gtx layout.Context) layout.Dimensions {
			return label(a.th, 30, ch.Title, a.c.Text, font.Bold).Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 4, Bottom: 22}.Layout(gtx, label(a.th, 16, ch.Short, a.c.Dim, font.Normal).Layout)
		},
	}
	for i := range ch.Blocks {
		b := &ch.Blocks[i]
		items = append(items, func(gtx layout.Context) layout.Dimensions { return a.block(gtx, b) })
	}
	if a.openError != "" {
		items = append(items, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 6}.Layout(gtx, label(a.th, 13, a.openError, a.c.Error, font.Normal).Layout)
		})
	}
	items = append(items, a.pager)
	return layout.Inset{Top: 30, Bottom: 8, Left: 40, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(a.th, &a.pageList).Layout(gtx, len(items), func(gtx layout.Context, i int) layout.Dimensions {
			if m := gtx.Dp(720); gtx.Constraints.Max.X > m {
				gtx.Constraints.Max.X = m
			}
			return items[i](gtx)
		})
	})
}

func (a *App) block(gtx layout.Context, b *Block) layout.Dimensions {
	switch b.Kind {
	case Heading:
		return layout.Inset{Top: 18, Bottom: 8}.Layout(gtx, label(a.th, 19, b.Text, a.c.Text, font.SemiBold).Layout)
	case Tip:
		return a.tip(gtx, b)
	case Command:
		return a.command(gtx, b)
	case Action:
		return a.action(gtx, b)
	default:
		return layout.Inset{Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			l := label(a.th, 15, b.Text, a.c.Text, font.Normal)
			l.LineHeightScale = 1.45
			return l.Layout(gtx)
		})
	}
}

// tip: a green note with a light bulb.
func (a *App) tip(gtx layout.Context, b *Block) layout.Dimensions {
	return layout.Inset{Top: 4, Bottom: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return background(gtx, a.c.TipBg, 10, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Inset{Top: 12, Bottom: 12, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return iconAt(gtx, icTip, a.c.TipEdge, 20) }),
					hspace(10),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						l := label(a.th, 14, b.Text, a.c.Text, font.Normal)
						l.LineHeightScale = 1.4
						return l.Layout(gtx)
					}),
				)
			})
		})
	})
}

// command: the command in a code line with a copy button, what it does underneath.
func (a *App) command(gtx layout.Context, b *Block) layout.Dimensions {
	c := a.button(b)
	if c.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(b.Text))})
		a.copied, a.copiedAt = b, gtx.Now
		a.invalidate()
	}
	done := a.copied == b && gtx.Now.Sub(a.copiedAt) < 2*time.Second
	if done {
		gtx.Execute(op.InvalidateCmd{At: a.copiedAt.Add(2 * time.Second)})
	}
	return layout.Inset{Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return background(gtx, a.c.Code, 8, func(gtx layout.Context) layout.Dimensions {
					return border(gtx, a.c.Border, 8, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Inset{Top: 4, Bottom: 4, Left: 14, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									prefix := "$ "
									if !strings.ContainsAny(b.Text, " /") || strings.HasPrefix(b.Text, "/") || strings.HasPrefix(b.Text, "Super") || strings.Contains(b.Text, "=") {
										prefix = "" // keys, paths and boot options are not shell commands
									}
									l := label(a.th, 15, prefix+b.Text, a.c.CodeText, font.Normal)
									l.Font.Typeface = mono
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									ic, col := icCopy, a.c.Dim
									if done {
										ic, col = icDone, a.c.TipEdge
									}
									return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										bg := a.c.Code
										if c.Hovered() {
											bg = a.c.CardHov
										}
										return background(gtx, bg, 6, func(gtx layout.Context) layout.Dimensions {
											return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return iconAt(gtx, ic, col, 18)
											})
										})
									})
								}),
							)
						})
					})
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 5, Left: 4}.Layout(gtx, label(a.th, 13, b.Note, a.c.Dim, font.Normal).Layout)
			}),
		)
	})
}

// action: a rounded button that opens an app or a page.
func (a *App) action(gtx layout.Context, b *Block) layout.Dimensions {
	c := a.button(b)
	if c.Clicked(gtx) {
		a.openError = ""
		var err error
		if len(b.Open.Argv) == 2 && b.Open.Argv[0] == "xdg-open" {
			err = openurl.Open(b.Open.Argv[1])
		} else {
			err = launch(b.Open.Argv)
		}
		if err != nil {
			a.openError = "Could not open " + b.Open.Label + ": " + err.Error()
		}
	}
	return layout.Inset{Top: 2, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			bg := a.c.Accent
			if c.Hovered() {
				bg = blend(a.c.Accent, a.c.Text, 0.15)
			}
			return background(gtx, bg, 20, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 9, Bottom: 9, Left: 18, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(label(a.th, 14, b.Open.Label, a.c.OnAccent, font.SemiBold).Layout),
						hspace(8),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return iconAt(gtx, icOpen, a.c.OnAccent, 16) }),
					)
				})
			})
		})
	})
}

// pager: the chapter before and after.
func (a *App) pager(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: 30, Bottom: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if a.Chapter == 0 {
					return layout.Dimensions{}
				}
				return a.pageButton(gtx, &a.prev, "Previous", Book[a.Chapter-1].Title, icPrev, true)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if a.Chapter == len(Book)-1 {
					return layout.Dimensions{}
				}
				return a.pageButton(gtx, &a.next, "Next", Book[a.Chapter+1].Title, icNext, false)
			}),
		)
	})
}

func (a *App) pageButton(gtx layout.Context, c *widget.Clickable, small, title string, ic *widget.Icon, left bool) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg := a.c.Card
		if c.Hovered() {
			bg = a.c.CardHov
		}
		return background(gtx, bg, 10, func(gtx layout.Context) layout.Dimensions {
			return border(gtx, a.c.Border, 10, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					align := layout.Start
					if !left {
						align = layout.End
					}
					text := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical, Alignment: align}.Layout(gtx,
							layout.Rigid(label(a.th, 11, strings.ToUpper(small), a.c.Dim, font.Bold).Layout),
							layout.Rigid(label(a.th, 14, title, a.c.Text, font.SemiBold).Layout),
						)
					})
					arrow := layout.Rigid(func(gtx layout.Context) layout.Dimensions { return iconAt(gtx, ic, a.c.Accent, 22) })
					if left {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx, arrow, hspace(8), text)
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, text, hspace(8), arrow)
				})
			})
		})
	})
}

// launch starts a program detached from the guide.
func launch(argv []string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
