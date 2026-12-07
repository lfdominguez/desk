package ui

import (
	"time"

	"github.com/lfdominguez/desk/internal/kanban"
)

// demoTime gives the demo's cards a history of columns and its time log a
// week of work, so the Time view has something to show.
func demoTime(b *kanban.Board, path string, now time.Time) {
	var worked []*kanban.Card // the cards with a session, the archived ones too
	for ci := range b.Columns {
		for i := range b.Columns[ci].Cards {
			c := &b.Columns[ci].Cards[i]
			c.Created = now.AddDate(0, 0, -6).Add(time.Duration(i) * time.Hour)
			c.Moves = []kanban.Move{{"To do", c.Created}}
			if ci >= b.Column("In progress") {
				c.Moves = append(c.Moves, kanban.Move{"In progress", c.Created.Add(20 * time.Hour)})
			}
			if t := b.Columns[ci].Title; t != "In progress" && t != "To do" {
				c.Moves = append(c.Moves, kanban.Move{t, now.Add(-time.Duration(3+i) * time.Hour)})
			}
			if c.Session.ID != "" {
				worked = append(worked, c)
			}
		}
	}
	for i := range b.Archive {
		c := &b.Archive[i]
		f := c.Finished
		c.Created = f.Add(-time.Duration(50+20*i) * time.Hour)
		c.Moves = []kanban.Move{{"To do", c.Created}, {"In progress", f.Add(-time.Duration(26+9*i) * time.Hour)}, {"Review", f.Add(-time.Duration(5+i) * time.Hour)}, {"Done", f}}
		worked = append(worked, c)
	}
	day := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
	you := []int{35, 80, 50, 0, 95, 60, 25} // minutes a day, today first
	for d, mins := range you {
		start := day.AddDate(0, 0, -d)
		for j := 0; mins > 0 && len(worked) > 0; j++ {
			c := worked[(d+j)%len(worked)]
			span := min(mins, 25)
			at := start.Add(time.Duration(j) * 70 * time.Minute)
			if at.After(now) {
				break
			}
			kanban.AppendTime(kanban.TimePath(path), kanban.TimeEntry{Kind: kanban.TimeYou, Card: c.ID, Org: c.Org, At: at, Secs: span * 60})
			kanban.AppendTime(kanban.TimePath(path), kanban.TimeEntry{Kind: kanban.TimeClaude, Card: c.ID, Org: c.Org, At: at.Add(5 * time.Minute), Secs: span * 60 * (2 + j%3) / 2})
			mins -= span
		}
	}
}
