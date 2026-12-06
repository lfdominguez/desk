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

// TestFullScrollbackKeepsBlocks: once the scrollback is full, every new line
// drops its oldest, which used to leave the marks on stale line indexes: a
// prompt at the bottom row kept its index while its line scrolled up, so
// the command read at C was empty and no block was made (the pane lost its
// blocks until a clear moved the prompt to the top). The marks move up with
// the drops, and the blocks stay on their own lines.
func TestFullScrollbackKeepsBlocks(t *testing.T) {
	term := &Term{emu: vt.NewEmulator(20, 3), keepClears: true}
	term.emu.SetScrollbackSize(4)
	term.emu.RegisterOscHandler(133, term.osc133)
	run := func(cmd, out string) {
		term.write([]byte("$ \x1b]133;B\x07"))
		term.write([]byte(cmd + "\r\n\x1b]133;C\x07"))
		term.write([]byte(out + "\x1b]133;D;0\x07"))
	}
	run("seq 9", "1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7\r\n8\r\n9\r\n") // fills the scrollback
	run("df", "/dev/sda1 42%\r\n")
	run("uptime", "up 3 days\r\n")
	if len(term.blocks) != 3 {
		t.Fatalf("%d blocks, want 3: %+v", len(term.blocks), term.blocks)
	}
	for _, b := range term.blocks[1:] {
		if b.stale || strings.TrimRight(term.line(b.Start), " ") != "$ "+b.Cmd {
			t.Errorf("block %q starts on %q (stale %v)", b.Cmd, term.line(b.Start), b.stale)
		}
	}
	if b := term.blocks[2]; b.Output != "up 3 days" {
		t.Errorf("output %q", b.Output)
	}
	term.write([]byte("\x1b[H\x1b[2J$ \x1b]133;B\x07")) // a clear, at the top: the blocks above stay
	for _, b := range term.blocks {
		if b.stale && b.End > 0 {
			t.Errorf("block %q went stale after a clear", b.Cmd)
		}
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
