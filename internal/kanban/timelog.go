package kanban

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Kinds of a TimeEntry.
const (
	TimeClaude = "claude" // a card's Claude on a turn
	TimeYou    = "you"    // the user active in desk, on a card or none
)

// TimeEntry is a stretch of time spent: Secs from At, by Kind, on Card
// (its ID, "" none) of Org.
type TimeEntry struct {
	Kind string    `json:"kind"`
	Card string    `json:"card,omitempty"`
	Org  string    `json:"org,omitempty"`
	At   time.Time `json:"at"`
	Secs int       `json:"secs"`
}

// TimePath is the time log, beside the board.
func TimePath(boardPath string) string {
	return filepath.Join(filepath.Dir(boardPath), "time.jsonl")
}

// AppendTime adds e to the time log at path.
func AppendTime(path string, e TimeEntry) error { return appendLine(path, e) }

// LoadTime reads the time log; a missing file is an empty one, and a torn
// line (a crash mid-append) is skipped.
func LoadTime(path string) []TimeEntry {
	data, _ := os.ReadFile(path)
	var out []TimeEntry
	for _, l := range strings.Split(string(data), "\n") {
		var e TimeEntry
		if json.Unmarshal([]byte(l), &e) == nil && e.Kind != "" {
			out = append(out, e)
		}
	}
	return out
}
