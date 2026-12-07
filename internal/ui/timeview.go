package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"io"
	"slices"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/layout"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// The Time view (the sidebar's Time, under All cards): the range's
// headline numbers, a bar per day (you and Claude stacked), the phases of
// the cards finished in it, and where the time went by organization, card
// and label. Toggl's summary report and Linear's cycle time, kept small.

const viewTime = "time"

// Its colors: you and Claude, as everywhere in it, and the phases' (kit's
// accents but those two's blue and purple).
var (
	cYou    = kit.CAcc
	cClaude = kit.CPurple
	cPhases = []color.NRGBA{kit.Accents[5], kit.COrange, kit.CGreen, kit.Accents[6], kit.Accents[7], kit.Accents[0]}
)

// timeNow is the clock the view reads; tests and docshots pin it.
var timeNow = time.Now

// report is the time report of span for org ("" all) at now: the board's
// and the archive's cards, the log and the span being measured.
func (u *ui) report(span int, org string, now time.Time) timeReport {
	log := u.timeLog()
	if a := u.act; !a.from.IsZero() {
		log = append(slices.Clip(log), kanban.TimeEntry{Kind: kanban.TimeYou, Card: a.card, Org: a.org, At: a.from, Secs: int(a.last.Sub(a.from).Seconds())})
	}
	var cols []string
	for _, c := range u.b.Columns {
		cols = append(cols, c.Title)
	}
	from, to := timeRange(span, now)
	return buildTimeReport(slices.Concat(u.boardCards(), u.b.Archive), log, from, to, org, cols)
}

// viewReport is the view's report, kept until the board, the log, the
// range, the day or the span being measured (by the minute) changes.
func (u *ui) viewReport() *timeReport {
	now := timeNow()
	k := fmt.Sprint(u.gen, u.tlGen, u.tmSpan, now.Format(time.DateOnly), u.act.from.Unix(), u.act.last.Unix()/60)
	if u.tmCache == nil || k != u.tmKey {
		r := u.report(u.tmSpan, "", now)
		u.tmCache, u.tmKey = &r, k
	}
	return u.tmCache
}

// timeView draws the Time view.
func (u *ui) timeView(gtx layout.Context) layout.Dimensions {
	k := u.k
	gtx.Constraints.Min = gtx.Constraints.Max
	kit.Fill(gtx, kit.CPane)
	r := u.viewReport()
	head := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return u.choice(gtx, "tmSpan", timeSpans, u.tmSpan, func(int) color.NRGBA { return color.NRGBA{} }, func(i int) { u.tmSpan = i })
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, 0)}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d, ok := k.Button(gtx, "tmCopy", kit.CPanelCard, kit.CHover, kit.RCtl, layout.Inset{Top: 6, Bottom: 6, Left: 12, Right: 12}, k.Lbl("Copy", 13, kit.CText, kit.Semi(kit.Sans)))
				if ok {
					gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(bytes.NewReader([]byte(timeText(*r))))})
					u.showToast("Time report copied", false)
				}
				return d
			}))
	}
	gap := func(w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return layout.Inset{Top: 14}.Layout(gtx, w) }
	}
	rows := []layout.Widget{head, gap(u.timeTiles(r)), gap(u.timeChart(r)), gap(u.timePhases(r))}
	for _, t := range []struct {
		id, title string
		rows      []timeRow
	}{{"tmOrg", "By organization", r.orgs}, {"tmCard", "By card", r.cards}, {"tmLab", "By label", r.labels}} {
		if len(t.rows) > 0 {
			rows = append(rows, gap(u.timeTable(t.id, t.title, t.rows)))
		}
	}
	rows = append(rows, kit.VGap(24))
	w := min(gtx.Constraints.Max.X-gtx.Dp(48), gtx.Dp(900))
	return layout.Inset{Top: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.N.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, gtx.Constraints.Max.Y)}
			return u.tmList.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
		})
	})
}

// timeBox is a section of the view: a card with a title over w.
func (u *ui) timeBox(title string, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return kit.Boxed(kit.CCard, kit.CRim, kit.RCard, layout.UniformInset(16), func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(u.k.Lbl(title, 13, kit.CText, kit.Semi(kit.Sans))),
				layout.Rigid(kit.VGap(12)),
				layout.Rigid(w))
		})(gtx)
	}
}

// timeTiles is the headline: your time, Claude's, cards finished, the
// median cycle time.
func (u *ui) timeTiles(r *timeReport) layout.Widget {
	k := u.k
	tiles := []struct {
		name, value string
		c           color.NRGBA
	}{{"You, active", dur(r.you), cYou}, {"Claude, working", dur(r.claude), cClaude}, {"Cards finished", fmt.Sprint(r.finished), kit.CGreen}, {"Median cycle time", dur(r.cycle), kit.COrange}}
	return func(gtx layout.Context) layout.Dimensions {
		var kids []layout.FlexChild
		for i, t := range tiles {
			if i > 0 {
				kids = append(kids, layout.Rigid(kit.HGap(10)))
			}
			kids = append(kids, layout.Flexed(1, kit.Boxed(kit.CCard, kit.CRim, kit.RCard, layout.Inset{Top: 14, Bottom: 14, Left: 16, Right: 16}, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(kit.Dot(t.c)), layout.Rigid(kit.HGap(7)), layout.Rigid(k.Lbl(t.name, 12, kit.CText3, kit.Medium(kit.Sans))))
					}),
					layout.Rigid(kit.VGap(6)),
					layout.Rigid(k.Lbl(t.value, 24, kit.CText, kit.Semi(kit.Sans))))
			})))
		}
		return layout.Flex{}.Layout(gtx, kids...)
	}
}

// legend is the chart's key: you and Claude.
func (u *ui) legend(gtx layout.Context) layout.Dimensions {
	k := u.k
	item := func(c color.NRGBA, s string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(kit.Dot(c)), layout.Rigid(kit.HGap(6)), layout.Rigid(k.Lbl(s, 12, kit.CText2, kit.Sans)))
			})
		})
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, item(cYou, "You"), item(cClaude, "Claude"))
}

// timeChart is a bar per day, you under Claude, scaled to the busiest.
func (u *ui) timeChart(r *timeReport) layout.Widget {
	k := u.k
	return u.timeBox("By day", func(gtx layout.Context) layout.Dimensions {
		top := time.Duration(0)
		for _, d := range r.days {
			top = max(top, d.you+d.claude)
		}
		chartH, n := gtx.Dp(120), len(r.days)
		colW := gtx.Constraints.Max.X / max(n, 1)
		barW := min(colW*3/5, gtx.Dp(48))
		var kids []layout.FlexChild
		for _, d := range r.days {
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(colW, gtx.Constraints.Max.Y))
				gtx.Constraints.Min.Y = 0
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						c := kit.CText3
						if d.you+d.claude == 0 || n > 14 { // the same height, unseen: the bars keep one baseline (a month's are too narrow for it)
							c = color.NRGBA{}
						}
						return k.Lbl(dur(d.you+d.claude), 11, c, kit.Sans)(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						x0 := (colW - barW) / 2
						h := func(v time.Duration) int {
							if top == 0 {
								return 0
							}
							return int(int64(chartH) * int64(v) / int64(top))
						}
						yh, ch := h(d.you), h(d.claude)
						kit.FillRRect(gtx.Ops, image.Rect(x0, chartH-1, x0+barW, chartH), 0, kit.CLine) // the baseline
						if yh > 0 {
							kit.FillRRect(gtx.Ops, image.Rect(x0, chartH-yh, x0+barW, chartH), 0, cYou)
						}
						if ch > 0 {
							kit.FillRRect(gtx.Ops, image.Rect(x0, chartH-yh-ch, x0+barW, chartH-yh), 0, cClaude)
						}
						return layout.Dimensions{Size: image.Pt(colW, chartH)}
					}),
					layout.Rigid(kit.VGap(6)),
					layout.Rigid(k.Lbl(dayName(d.day, n), 11, kit.CText2, kit.Sans)))
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, kids...) }),
			layout.Rigid(kit.VGap(10)),
			layout.Rigid(u.legend))
	})
}

// dayName is a day's label under its bar: the weekday for a week or less,
// else the day of the month.
func dayName(d time.Time, n int) string {
	if n <= 7 {
		return d.Format("Mon 2")
	}
	return d.Format("2")
}

// timePhases is the median time the cards finished spent in each column,
// as one bar split by column, with cycle and lead time beside.
func (u *ui) timePhases(r *timeReport) layout.Widget {
	k := u.k
	return u.timeBox("Phases of the cards finished", func(gtx layout.Context) layout.Dimensions {
		if len(r.phases) == 0 {
			return k.Lbl("No card finished in this range.", 13, kit.CText3, kit.Sans)(gtx)
		}
		var sum time.Duration
		for _, p := range r.phases {
			sum += p.median
		}
		bar := func(gtx layout.Context) layout.Dimensions {
			w, h := gtx.Constraints.Max.X, gtx.Dp(14)
			x := 0
			for i, p := range r.phases {
				pw := int(int64(w) * int64(p.median) / int64(max(sum, 1)))
				if i == len(r.phases)-1 {
					pw = w - x
				}
				kit.FillRRect(gtx.Ops, image.Rect(x, 0, x+max(pw-2, 1), h), 0, cPhases[i%len(cPhases)])
				x += pw
			}
			return layout.Dimensions{Size: image.Pt(w, h)}
		}
		var keys []layout.Widget
		for i, p := range r.phases {
			keys = append(keys, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(kit.Dot(cPhases[i%len(cPhases)])), layout.Rigid(kit.HGap(6)),
						layout.Rigid(k.Lbl(fmt.Sprintf("%s %s", p.col, dur(p.median)), 12, kit.CText2, kit.Sans)))
				})
			})
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(bar),
			layout.Rigid(kit.VGap(10)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return kit.Wrap(gtx, 6, keys) }),
			layout.Rigid(kit.VGap(8)),
			layout.Rigid(k.Lbl(fmt.Sprintf("Median, per card that went through the column · cycle time %s (first In progress to Done) · lead time %s (made to Done)", dur(r.cycle), dur(r.lead)), 12, kit.CText3, kit.Sans)))
	})
}

// timeTable is a breakdown: a row per name with your time, Claude's and a
// bar of the total; a card's row opens its session.
func (u *ui) timeTable(id, title string, rows []timeRow) layout.Widget {
	k := u.k
	return u.timeBox(title, func(gtx layout.Context) layout.Dimensions {
		top := rows[0].total()
		numW := gtx.Dp(72)
		cell := func(s string, c color.NRGBA) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(numW, gtx.Dp(18)))
				return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return k.Lbl(s, 12, c, kit.Sans)(gtx)
				})
			})
		}
		line := func(name string, nameC color.NRGBA, you, claude string, total time.Duration) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return k.Label(gtx, name, 13, nameC, kit.Sans, 1)
					}),
					cell(you, cYou), cell(claude, cClaude),
					layout.Rigid(kit.HGap(12)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						w, h := gtx.Dp(120), gtx.Dp(6)
						if total > 0 && top > 0 {
							kit.FillRRect(gtx.Ops, image.Rect(0, 0, max(int(int64(w)*int64(total)/int64(top)), 2), h), h/2, kit.Mix(kit.CText3, kit.CCard, .3))
						}
						return layout.Dimensions{Size: image.Pt(w, h)}
					}))
			}
		}
		kids := []layout.FlexChild{layout.Rigid(line("", kit.CText3, "You", "Claude", 0)), layout.Rigid(kit.VGap(4))}
		for i, row := range rows {
			l := line(row.name, kit.CText, dur(row.you), dur(row.claude), row.total())
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if row.card == "" {
					return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, l)
				}
				d, ok := k.Button(gtx, fmt.Sprint(id, i), color.NRGBA{}, kit.CHover, kit.RCtl, layout.Inset{Top: 4, Bottom: 4}, l)
				if ok {
					card := row.card
					u.post = func() { u.openSession(card) }
				}
				return d
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
}
