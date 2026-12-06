package vt

import (
	"slices"

	uv "github.com/charmbracelet/ultraviolet"
)

// DefaultScrollbackSize is the default maximum number of lines in the scrollback buffer.
const DefaultScrollbackSize = 10000

// Scrollback represents a scrollback buffer that stores lines scrolled off the screen.
type Scrollback struct {
	lines    []uv.Line
	wrap     []bool // desk patch: lines[i] continues on lines[i+1] (autowrap)
	maxLines int
	dropped  int // desk patch: lines dropped off the top since the start
}

// Dropped is how many of the oldest lines the buffer has dropped past its
// size since it was made (Clear's and a reflow's, whose ResizeMap places
// them, don't count). desk patch: a host keeping
// marks on line indexes moves them up by as many.
func (s *Scrollback) Dropped() int {
	if s == nil {
		return 0
	}
	return s.dropped
}

// NewScrollback creates a new scrollback buffer with the given maximum number of lines.
func NewScrollback(maxLines int) *Scrollback {
	if maxLines <= 0 {
		maxLines = DefaultScrollbackSize
	}
	return &Scrollback{
		lines:    make([]uv.Line, 0, min(maxLines, 1000)), // Pre-allocate reasonable capacity
		maxLines: maxLines,
	}
}

// Push adds a line to the scrollback buffer.
// If the buffer is full, the oldest line is removed.
func (s *Scrollback) Push(line uv.Line) {
	s.push(line, false)
}

// push adds a line and whether autowrap continued it on the next one. desk
// patch: a wrapped line keeps its trailing blanks, they are part of the text
// a reflow joins.
func (s *Scrollback) push(line uv.Line, wrapped bool) {
	if s == nil || s.maxLines <= 0 {
		return
	}

	// Find last non-empty cell to trim trailing empty cells.
	// This helps with wrapping and window resizing.
	end := len(line)
	if !wrapped {
		end = 0
		for i := len(line) - 1; i >= 0; i-- {
			c := &line[i]
			if !c.IsZero() && !c.Equal(&uv.EmptyCell) {
				end = i + 1
				break
			}
		}
	}

	// Clone the line content up to and including the last non-empty cell
	cloned := slices.Clone(line[:end])

	if len(s.lines) >= s.maxLines {
		// Drop the oldest line by reslicing: append reallocates (and copies)
		// only when the capacity runs out, instead of shifting every line on
		// every push.
		s.lines[0] = nil
		s.lines = s.lines[1:]
		s.wrap = s.wrap[1:]
		s.dropped++
	}
	s.lines = append(s.lines, cloned)
	s.wrap = append(s.wrap, wrapped)
}

// Wrapped reports whether line index continues on the next one (autowrap).
// desk patch.
func (s *Scrollback) Wrapped(index int) bool {
	return s != nil && index >= 0 && index < len(s.wrap) && s.wrap[index]
}

// PushN adds n lines from the buffer starting at line y to the scrollback.
func (s *Scrollback) PushN(buf *uv.RenderBuffer, y, n int) {
	if s == nil || buf == nil || n <= 0 {
		return
	}

	for i := range min(n, buf.Height()-y) {
		if line := buf.Line(y + i); line != nil {
			s.Push(line)
		}
	}
}

// Len returns the number of lines in the scrollback buffer.
func (s *Scrollback) Len() int {
	if s == nil {
		return 0
	}
	return len(s.lines)
}

// MaxLines returns the maximum number of lines the scrollback buffer can hold.
func (s *Scrollback) MaxLines() int {
	if s == nil {
		return 0
	}
	return s.maxLines
}

// SetMaxLines sets the maximum number of lines in the scrollback buffer.
// If the current number of lines exceeds the new maximum, oldest lines are removed.
func (s *Scrollback) SetMaxLines(maxLines int) {
	if s == nil || maxLines <= 0 {
		return
	}

	s.maxLines = maxLines
	if len(s.lines) > maxLines {
		// Remove oldest lines
		s.dropped += len(s.lines) - maxLines // desk patch
		s.lines = s.lines[len(s.lines)-maxLines:]
		s.wrap = s.wrap[len(s.wrap)-maxLines:] // desk patch
	}
}

// Line returns the line at the given index.
// Index 0 is the oldest line, Len()-1 is the most recent.
// Returns nil if index is out of bounds.
func (s *Scrollback) Line(index int) uv.Line {
	if s == nil || index < 0 || index >= len(s.lines) {
		return nil
	}
	return s.lines[index]
}

// Lines returns all lines in the scrollback buffer.
// Index 0 is the oldest line.
func (s *Scrollback) Lines() []uv.Line {
	if s == nil {
		return nil
	}
	return s.lines
}

// Clear removes all lines from the scrollback buffer.
func (s *Scrollback) Clear() {
	if s == nil {
		return
	}
	s.lines = s.lines[:0]
	s.wrap = s.wrap[:0] // desk patch
}

// CellAt returns the cell at the given position in the scrollback buffer.
// x is the column, y is the line index (0 = oldest).
// Returns nil if position is out of bounds.
func (s *Scrollback) CellAt(x, y int) *uv.Cell {
	line := s.Line(y)
	if line == nil || x < 0 || x >= len(line) {
		return nil
	}
	return &line[x]
}
