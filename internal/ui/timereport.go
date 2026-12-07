package ui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/links"
)

// The Time view's numbers, from the board and the time log alone (no
// window): pure functions over fixed clocks, so tests pin them down.

// timeSpans are the Time view's ranges.
var timeSpans = []string{"Today", "This week", "Last 7 days", "This month"}

// timeRange is span's (timeSpans' index) days, from the start of its first
// to the end of today.
func timeRange(span int, now time.Time) (from, to time.Time) {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	to = day.AddDate(0, 0, 1)
	switch span {
	case 1: // since Monday
		return day.AddDate(0, 0, -(int(day.Weekday())+6)%7), to
	case 2:
		return day.AddDate(0, 0, -6), to
	case 3:
		return day.AddDate(0, 0, 1-day.Day()), to
	}
	return day, to
}

// timeRow is one line of a breakdown: you and Claude on it.
type timeRow struct {
	name, card  string // card: its ID, in the by-card table
	you, claude time.Duration
}

func (r timeRow) total() time.Duration { return r.you + r.claude }

// dayTime is one day of the chart.
type dayTime struct {
	day         time.Time
	you, claude time.Duration
}

// phaseTime is how long the cards finished spent in a column.
type phaseTime struct {
	col          string
	median, mean time.Duration
	n            int // cards that went through it
}

// timeReport is the Time view: the range's totals, its days, the
// breakdowns, and the phases of the cards finished in it.
type timeReport struct {
	from, to            time.Time
	you, claude         time.Duration
	finished            int
	cycle, lead         time.Duration // medians; 0 none
	days                []dayTime
	orgs, cards, labels []timeRow
	phases              []phaseTime
}

// timeTop is how many cards the by-card table lists.
const timeTop = 10

// buildTimeReport is the report over cards (the board's and the archive's)
// and log, from from to to, of org ("" all); cols orders the phases.
func buildTimeReport(cards []kanban.Card, log []kanban.TimeEntry, from, to time.Time, org string, cols []string) timeReport {
	r := timeReport{from: from, to: to}
	byID := map[string]*kanban.Card{}
	for i := range cards {
		byID[cards[i].ID] = &cards[i]
	}
	for d := from; d.Before(to); d = d.AddDate(0, 0, 1) {
		r.days = append(r.days, dayTime{day: d})
	}
	orgs, cardRows, labels := map[string]*timeRow{}, map[string]*timeRow{}, map[string]*timeRow{}
	add := func(m map[string]*timeRow, key, name, card string, e kanban.TimeEntry) {
		row := m[key]
		if row == nil {
			row = &timeRow{name: name, card: card}
			m[key] = row
		}
		if d := time.Duration(e.Secs) * time.Second; e.Kind == kanban.TimeYou {
			row.you += d
		} else {
			row.claude += d
		}
	}
	for _, e := range log {
		if e.At.Before(from) || !e.At.Before(to) || (org != "" && e.Org != org) {
			continue
		}
		d := time.Duration(e.Secs) * time.Second
		i := slices.IndexFunc(r.days, func(x dayTime) bool { return !e.At.Before(x.day) && e.At.Before(x.day.AddDate(0, 0, 1)) })
		if e.Kind == kanban.TimeYou {
			r.you += d
			r.days[i].you += d
		} else {
			r.claude += d
			r.days[i].claude += d
		}
		add(orgs, e.Org, cmpName(e.Org), "", e)
		c := byID[e.Card]
		switch {
		case e.Card == "":
			add(cardRows, "", "No card", "", e)
		case c == nil:
			add(cardRows, e.Card, "A deleted card", "", e)
		default:
			add(cardRows, e.Card, c.Key()+" "+cardTitle(c), c.ID, e)
			for _, l := range c.Labels {
				add(labels, l, "#"+l, "", e)
			}
		}
	}
	r.orgs, r.cards, r.labels = sortedRows(orgs), sortedRows(cardRows), sortedRows(labels)
	if len(r.cards) > timeTop {
		r.cards = r.cards[:timeTop]
	}
	r.finished, r.cycle, r.lead, r.phases = phases(cards, from, to, org, cols)
	return r
}

// sortedRows is m's rows, most time first.
func sortedRows(m map[string]*timeRow) []timeRow {
	var out []timeRow
	for _, r := range m {
		out = append(out, *r)
	}
	slices.SortFunc(out, func(a, b timeRow) int {
		return cmp.Or(cmp.Compare(b.total(), a.total()), strings.Compare(a.name, b.name))
	})
	return out
}

// phases is how many cards were finished from from to to (of org, "" all),
// their median cycle time (first In progress to Done) and lead time (made
// to Done), and the time they spent in each column but Done, in cols'
// order then the rest's.
func phases(cards []kanban.Card, from, to time.Time, org string, cols []string) (n int, cycle, lead time.Duration, out []phaseTime) {
	var cycles, leads []time.Duration
	per := map[string][]time.Duration{}
	for _, c := range cards {
		f := c.Finished
		if f.IsZero() || f.Before(from) || !f.Before(to) || (org != "" && c.Org != org) || c.AdHoc {
			continue
		}
		n++
		leads = append(leads, f.Sub(c.Created))
		started := false
		for i, m := range c.Moves {
			if strings.EqualFold(m.Col, "In progress") && !started {
				started = true
				cycles = append(cycles, f.Sub(m.At))
			}
			if strings.EqualFold(m.Col, "Done") {
				continue
			}
			end := f
			if i+1 < len(c.Moves) {
				end = c.Moves[i+1].At
			}
			if end.After(m.At) {
				per[m.Col] = append(per[m.Col], end.Sub(m.At))
			}
		}
	}
	names := slices.Clone(cols)
	for col := range per {
		if !slices.Contains(names, col) {
			names = append(names, col)
		}
	}
	for _, col := range names {
		if ds := per[col]; len(ds) > 0 {
			var sum time.Duration
			for _, d := range ds {
				sum += d
			}
			out = append(out, phaseTime{col: col, median: median(ds), mean: sum / time.Duration(len(ds)), n: len(ds)})
		}
	}
	return n, median(cycles), median(leads), out
}

// median is ds' middle value (the two middle ones' mean), 0 for none.
func median(ds []time.Duration) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(ds))
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// dur is d as the view reads it: "1h 23m", "2d 4h" past a day, "–" none.
func dur(d time.Duration) string {
	switch {
	case d <= 0:
		return "–"
	case d >= 24*time.Hour:
		d = d.Round(time.Hour)
		if h := int(d.Hours()) % 24; h > 0 {
			return fmt.Sprintf("%dd %dh", int(d.Hours())/24, h)
		}
		return fmt.Sprintf("%dd", int(d.Hours())/24)
	case d < time.Minute:
		return "<1m"
	}
	return links.Spent(d)
}

// timeText is r as Markdown: the Desk agent's time_report.
func timeText(r timeReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**Time %s – %s**\n\n", r.from.Format("Mon Jan 2"), r.to.AddDate(0, 0, -1).Format("Mon Jan 2"))
	fmt.Fprintf(&b, "- You (active in desk): %s\n- Claude (turns): %s\n- Cards finished: %d\n- Median cycle time: %s\n- Median lead time: %s\n",
		dur(r.you), dur(r.claude), r.finished, dur(r.cycle), dur(r.lead))
	for _, t := range []struct {
		name string
		rows []timeRow
	}{{"By organization", r.orgs}, {"By card", r.cards}, {"By label", r.labels}} {
		if len(t.rows) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n**%s**\n", t.name)
		for _, row := range t.rows {
			fmt.Fprintf(&b, "- %s: you %s, Claude %s\n", row.name, dur(row.you), dur(row.claude))
		}
	}
	if len(r.phases) > 0 {
		b.WriteString("\n**Phases of the cards finished** (median, mean)\n")
		for _, p := range r.phases {
			fmt.Fprintf(&b, "- %s: %s, %s (%d cards)\n", p.col, dur(p.median), dur(p.mean), p.n)
		}
	}
	return b.String()
}
