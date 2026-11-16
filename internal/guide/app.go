// Package guide is the Zainium Guide: a small book about using Zainium OS, with every command
// ready to copy and buttons that open the apps it talks about.
package guide

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Zainium-Dynamics/zainium-guide/assets"
)

type App struct {
	w    *app.Window
	th   *material.Theme
	deco widget.Decorations
	logo paint.ImageOp

	chapter   int
	chapters  []widget.Clickable
	sideList  widget.List
	pageList  widget.List
	prev      widget.Clickable
	next      widget.Clickable
	buttons   map[*Block]*widget.Clickable // copy and open buttons, per block
	copied    *Block                       // the command copied last, for a short "Copied"
	copiedAt  time.Time
	openError string
}

var (
	icClose    = mustIcon(icons.NavigationClose)
	icMinimize = mustIcon(icons.ContentRemove)
	icMaximize = mustIcon(icons.ImageCropSquare)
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

// Run shows the guide until the window is closed.
func Run(w *app.Window) error {
	a := &App{w: w, th: newTheme(), buttons: map[*Block]*widget.Clickable{}}
	a.logo = decodePNG(assets.LogoSmall)
	a.chapters = make([]widget.Clickable, len(Book))
	a.sideList.Axis = layout.Vertical
	a.pageList.Axis = layout.Vertical
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.ConfigEvent:
			a.deco.Maximized = e.Config.Mode == app.Maximized
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			a.layout(gtx)
			e.Frame(gtx.Ops)
		}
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
	if i < 0 || i >= len(Book) || i == a.chapter {
		return
	}
	a.chapter = i
	a.pageList.Position = layout.Position{}
	a.openError = ""
}

func (a *App) layout(gtx layout.Context) {
	for i := range a.chapters {
		if a.chapters[i].Clicked(gtx) {
			a.show(i)
		}
	}
	if a.prev.Clicked(gtx) {
		a.show(a.chapter - 1)
	}
	if a.next.Clicked(gtx) {
		a.show(a.chapter + 1)
	}
	fill(gtx, colBg)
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

// titleBar draws the window's own decorations: COSMIC gives Gio none.
func (a *App) titleBar(gtx layout.Context) layout.Dimensions {
	if act := a.deco.Update(gtx); act != 0 {
		a.w.Perform(act)
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return background(gtx, colTitle, 0, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return a.deco.LayoutMove(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Top: 8, Bottom: 8, Left: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawImage(gtx, a.logo, 20) }),
							hspace(8),
							layout.Rigid(label(a.th, 13, "Zainium Guide", colText, font.SemiBold).Layout),
						)
					})
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.winButton(gtx, system.ActionMinimize, icMinimize) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.winButton(gtx, system.ActionMaximize, icMaximize) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.winButton(gtx, system.ActionClose, icClose) }),
		)
	})
}

func (a *App) winButton(gtx layout.Context, act system.Action, ic *widget.Icon) layout.Dimensions {
	c := a.deco.Clickable(act)
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg := colTitle
		if c.Hovered() {
			bg = colCardHov
			if act == system.ActionClose {
				bg = rgb(0xc42b1c)
			}
		}
		return background(gtx, bg, 0, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Bottom: 8, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				s := gtx.Dp(18)
				gtx.Constraints = layout.Exact(image.Pt(s, s))
				return ic.Layout(gtx, colText)
			})
		})
	})
}

// sidebar lists the chapters.
func (a *App) sidebar(gtx layout.Context) layout.Dimensions {
	w := gtx.Dp(270)
	gtx.Constraints = layout.Exact(image.Pt(w, gtx.Constraints.Max.Y))
	fill(gtx, colSide)
	return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(a.th, &a.sideList).Layout(gtx, len(Book), func(gtx layout.Context, i int) layout.Dimensions {
			c := &a.chapters[i]
			return layout.Inset{Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					bg := colSide
					switch {
					case i == a.chapter:
						bg = colSel
					case c.Hovered():
						bg = colCardHov
					}
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Inset{Top: 9, Bottom: 9, Left: 12, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(label(a.th, 14, Book[i].Title, colText, font.SemiBold).Layout),
								vspace(2),
								layout.Rigid(label(a.th, 12, Book[i].Short, colDim, font.Normal).Layout),
							)
						})
					})
				})
			})
		})
	})
}

// page shows the current chapter.
func (a *App) page(gtx layout.Context) layout.Dimensions {
	ch := &Book[a.chapter]
	items := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 4}.Layout(gtx, label(a.th, 12, "CHAPTER "+itoa(a.chapter+1)+" OF "+itoa(len(Book)), colDim, font.Medium).Layout)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 14}.Layout(gtx, label(a.th, 26, ch.Title, colText, font.Bold).Layout)
		},
	}
	for i := range ch.Blocks {
		b := &ch.Blocks[i]
		items = append(items, func(gtx layout.Context) layout.Dimensions { return a.block(gtx, b) })
	}
	if a.openError != "" {
		items = append(items, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 6}.Layout(gtx, label(a.th, 13, a.openError, rgb(0xff6b6b), font.Normal).Layout)
		})
	}
	items = append(items, a.pager)
	return layout.Inset{Top: 22, Bottom: 10, Left: 34, Right: 26}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(a.th, &a.pageList).Layout(gtx, len(items), func(gtx layout.Context, i int) layout.Dimensions {
			// keep lines readable on a wide screen
			if m := gtx.Dp(760); gtx.Constraints.Max.X > m {
				gtx.Constraints.Max.X = m
			}
			return items[i](gtx)
		})
	})
}

func (a *App) block(gtx layout.Context, b *Block) layout.Dimensions {
	switch b.Kind {
	case Heading:
		return layout.Inset{Top: 14, Bottom: 6}.Layout(gtx, label(a.th, 18, b.Text, colText, font.SemiBold).Layout)
	case Tip:
		return layout.Inset{Top: 6, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return background(gtx, colTip, 8, func(gtx layout.Context) layout.Dimensions {
				return border(gtx, colTipEdge, 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(12).Layout(gtx, label(a.th, 14, "Tip: "+b.Text, colText, font.Normal).Layout)
				})
			})
		})
	case Command:
		return a.command(gtx, b)
	case Action:
		return a.action(gtx, b)
	default:
		return layout.Inset{Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			l := label(a.th, 15, b.Text, colText, font.Normal)
			l.LineHeightScale = 1.35
			return l.Layout(gtx)
		})
	}
}

// command shows a command in a box with what it does and a Copy button.
func (a *App) command(gtx layout.Context, b *Block) layout.Dimensions {
	c := a.button(b)
	if c.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(b.Text))})
		a.copied, a.copiedAt = b, gtx.Now
		a.w.Invalidate()
	}
	copyText := "Copy"
	if a.copied == b && gtx.Now.Sub(a.copiedAt) < 2*time.Second {
		copyText = "Copied"
		gtx.Execute(op.InvalidateCmd{At: a.copiedAt.Add(2 * time.Second)})
	}
	return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return background(gtx, colCard, 8, func(gtx layout.Context) layout.Dimensions {
			return border(gtx, colBorder, 8, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									l := label(a.th, 15, b.Text, colAccent, font.Normal)
									l.Font.Typeface = mono
									return l.Layout(gtx)
								}),
								vspace(3),
								layout.Rigid(label(a.th, 13, b.Note, colDim, font.Normal).Layout),
							)
						}),
						hspace(10),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							bt := material.Button(a.th, c, copyText)
							bt.Background = colCardHov
							bt.Color = colText
							bt.TextSize = 13
							bt.Inset = layout.Inset{Top: 6, Bottom: 6, Left: 12, Right: 12}
							return bt.Layout(gtx)
						}),
					)
				})
			})
		})
	})
}

// action is a button that opens an app or a page.
func (a *App) action(gtx layout.Context, b *Block) layout.Dimensions {
	c := a.button(b)
	if c.Clicked(gtx) {
		a.openError = ""
		if err := launch(b.Open.Argv); err != nil {
			a.openError = "Could not open " + b.Open.Label + ": " + err.Error()
		}
	}
	return layout.Inset{Top: 2, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bt := material.Button(a.th, c, b.Open.Label)
		bt.TextSize = 14
		bt.Inset = layout.Inset{Top: 9, Bottom: 9, Left: 16, Right: 16}
		return bt.Layout(gtx)
	})
}

// pager goes to the chapter before or after.
func (a *App) pager(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: 24, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if a.chapter == 0 {
					return layout.Dimensions{}
				}
				bt := material.Button(a.th, &a.prev, "‹  "+Book[a.chapter-1].Title)
				bt.Background = colCard
				bt.Color = colText
				bt.TextSize = 13
				return bt.Layout(gtx)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if a.chapter == len(Book)-1 {
					return layout.Dimensions{}
				}
				bt := material.Button(a.th, &a.next, Book[a.chapter+1].Title+"  ›")
				bt.TextSize = 13
				return bt.Layout(gtx)
			}),
		)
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

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
