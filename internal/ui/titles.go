package ui

import (
	"context"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/tgfmt"
)

// Card titles are Haiku's: asked once a card's session has rested a while
// after a turn (titleIdle), so a card's name follows what its work turned
// into without an ask per turn, and never twice about the same conversation
// (Card.TitleSum). A title the user writes (Card.Named) stays theirs.

// nameCard is claude.Title; tests replace it.
var nameCard = claude.Title

// titleMsgs is how many of the latest messages Haiku reads.
const titleMsgs = 6

// titleIdle is how long a card's session rests after a turn before Haiku
// names it; tests shorten it.
var titleIdle = 2 * time.Minute

// titleSoon asks for card id's title once it has rested titleIdle: each
// call restarts the wait, so a card that keeps working is named only when
// it stops.
func (u *ui) titleSoon(id string) {
	u.titleWait[id]++
	n := u.titleWait[id]
	time.AfterFunc(titleIdle, func() {
		u.later(func() {
			if u.titleWait[id] == n {
				delete(u.titleWait, id)
				u.retitle(id)
			}
		})
	})
}

// retitle asks Haiku for card id's title off the UI goroutine, one ask per
// card at a time, and puts it on the card unless the user titled it since.
// A card at work waits for its next turn's end; a conversation already
// named from isn't asked about again.
func (u *ui) retitle(id string) {
	c := u.b.Card(id)
	if c == nil || c.Named || u.titling[id] || c.Status == kanban.StatusWorking {
		return
	}
	text := u.titleText(c)
	sum := titleSum(text)
	if sum == c.TitleSum {
		return
	}
	u.titling[id] = true
	about, org, acct, dir := "Current title: "+c.Title+"\n"+text, c.Org, orgs.Account(u.root, c.Org), u.cardDir(c)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		env, err := u.goEnv(org, "card") // part of the card's work: its sessions' provider
		t := ""
		if err == nil {
			t, err = nameCard(ctx, u.home, acct, dir, about, env...)
		}
		u.later(func() {
			delete(u.titling, id)
			c := u.b.Card(id)
			if err != nil || t == "" || c == nil || c.Named {
				return // ponytail: a failed ask keeps the title; the next rest asks again
			}
			c.TitleSum = sum
			c.Title = tgfmt.Clip(t, 80)
			u.save()
		})
	}()
}

// titleText is what Haiku reads to name c, past its current title: its
// request and the latest of its conversation, each cut short.
func (u *ui) titleText(c *kanban.Card) string {
	var b strings.Builder
	if c.Notes != "" {
		b.WriteString("\nWhat was asked:\n" + tgfmt.Clip(c.Notes, 2000) + "\n")
	}
	var said []string
	for _, m := range u.chat(c.ID) {
		if m.Who == "you" || m.Who == "claude" {
			said = append(said, m.Who+": "+tgfmt.Clip(strings.TrimSpace(m.Text), 600))
		}
	}
	if len(said) > 0 {
		b.WriteString("\nLatest of the conversation:\n" + strings.Join(said[max(0, len(said)-titleMsgs):], "\n\n") + "\n")
	}
	return b.String()
}

// titleSum is text hashed, kept as Card.TitleSum.
func titleSum(text string) string {
	h := fnv.New64a()
	h.Write([]byte(text))
	return fmt.Sprintf("%x", h.Sum64())
}
