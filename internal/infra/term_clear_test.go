package infra

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/vt"
)

// TestClearKeepsHistory: once integrated, `clear` (ESC[H ESC[2J ESC[3J)
// scrolls the screen's text into the scrollback instead of wiping it, so
// the lines a block points at keep their text; the screen is left blank,
// the cursor home.
func TestClearKeepsHistory(t *testing.T) {
	term := &Term{emu: vt.NewEmulator(20, 5), keepClears: true}
	term.write([]byte("one\r\ntwo\r\nthree"))
	term.write([]byte("\x1b[H\x1b[2J\x1b[3Jfour"))
	if sb := term.emu.ScrollbackLen(); sb != 3 {
		t.Fatalf("scrollback %d lines", sb)
	}
	for i, want := range []string{"one", "two", "three", "four"} {
		if got := strings.TrimRight(term.line(i), " "); got != want {
			t.Errorf("line %d: %q, want %q", i, got, want)
		}
	}
	if p := term.emu.CursorPosition(); p.Y != 0 || p.X != 4 {
		t.Errorf("cursor %+v", p)
	}
	term.write([]byte("\x1b[2J")) // a clear with nothing but one row: that row goes up
	if sb := term.emu.ScrollbackLen(); sb != 4 {
		t.Errorf("scrollback %d lines after a second clear", sb)
	}
}

// TestClearBeforeIntegration: a clear before the injection, and the
// injection's own clear, still wipe (the motd and the echo of the injected
// line go with it); the next one keeps.
func TestClearBeforeIntegration(t *testing.T) {
	term := &Term{emu: vt.NewEmulator(20, 2)}
	term.write([]byte("a\r\nb\r\nc\x1b[H\x1b[2J\x1b[3J"))
	if sb := term.emu.ScrollbackLen(); sb != 0 || term.keepClears {
		t.Errorf("before the injection: scrollback %d lines, keeping %v", sb, term.keepClears)
	}
	term.injected = true
	term.write([]byte("a\r\nb\r\nc\x1b[H\x1b[2J\x1b[3Jd"))
	if sb := term.emu.ScrollbackLen(); sb != 0 || !term.keepClears {
		t.Errorf("the injection's clear: scrollback %d lines, keeping %v", sb, term.keepClears)
	}
	term.write([]byte("\x1b[H\x1b[2J\x1b[3J"))
	if sb := term.emu.ScrollbackLen(); sb != 1 {
		t.Errorf("a later clear: scrollback %d lines", sb)
	}
}

// TestClearAltScreen: a full-screen program's clear stays its own.
func TestClearAltScreen(t *testing.T) {
	term := &Term{emu: vt.NewEmulator(20, 3), keepClears: true}
	term.write([]byte("\x1b[?1049hx\x1b[2J"))
	if sb, l := term.emu.ScrollbackLen(), strings.TrimSpace(term.line(0)); sb != 0 || l != "" {
		t.Errorf("scrollback %d, top %q", sb, l)
	}
}

// TestTextWrappedSpace: a command wrapped at a space keeps the space.
func TestTextWrappedSpace(t *testing.T) {
	term := &Term{emu: vt.NewEmulator(10, 4)}
	term.emu.Write([]byte("echo abcd efgh\r\nnext"))
	if got := term.text(pos{0, 0}, pos{1, 4}); got != "echo abcd efgh" {
		t.Errorf("wrapped: %q", got)
	}
	if got := term.text(pos{0, 0}, pos{2, 4}); got != "echo abcd efgh\nnext" {
		t.Errorf("then a line of its own: %q", got)
	}
}
