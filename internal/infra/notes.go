package infra

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Server notes: durable facts Claude learns about a server (where configs
// live, quirks, how to restart things), kept with the note tool in the
// organization's <Org>/.desk/servers/<server>.md (notesFile) and handed back
// the first time the server comes up in a conversation. Plain markdown, edit
// freely: a "## Pinned" section on top (sent whole, up to maxPinned), then
// dated "- YYYY-MM-DD fact" lines (the newest sent, up to maxNotes in all).

// maxNotes caps what a server's notes put into a prompt.
const maxNotes = 6000

// maxPinned caps the pinned part of it, keeping the first lines.
const maxPinned = 2000

// pinnedHead starts a notes file's pinned section.
const pinnedHead = "## Pinned"

// datedNote is a log line: "- 2026-01-31 fact".
var datedNote = regexp.MustCompile(`^- \d{4}-\d{2}-\d{2} `)

// notesPath is where a server's notes lived before they moved into the
// organization's folder, and still live for a tab without an infra dir.
func notesPath(org, server string) string {
	return filepath.Join(stateDir(), "notes", orgDirName(org), strings.ReplaceAll(server, "/", "_")+".md")
}

// notesFile is server's notes file for a tab of org whose dir is dir: in the
// org's .desk/servers when dir is its infra dir, where an older notesPath
// file moves first (renamed, or copied then removed across filesystems;
// never over a file already there).
func notesFile(org, dir, server string) string {
	old := notesPath(org, server)
	if !isInfraDir(dir) {
		return old
	}
	p := filepath.Join(filepath.Dir(dir), "servers", filepath.Base(old))
	if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
		if b, err := os.ReadFile(old); err == nil && os.MkdirAll(filepath.Dir(p), 0o700) == nil {
			if os.Rename(old, p) != nil && writeNotes(p, string(b)) == nil {
				os.Remove(old)
			}
		}
	}
	return p
}

func (t *Tab) notesFile(server string) string { return notesFile(t.org, t.dir, server) }

// notes is a notes file split: its pinned lines, then the rest (the log).
type notes struct{ pinned, log []string }

func parseNotes(s string) notes {
	var n notes
	lines := strings.Split(s, "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i < len(lines) && strings.TrimSpace(lines[i]) == pinnedHead {
		for i++; i < len(lines) && !strings.HasPrefix(lines[i], "## ") && !datedNote.MatchString(lines[i]); i++ {
			if strings.TrimSpace(lines[i]) != "" {
				n.pinned = append(n.pinned, lines[i])
			}
		}
	}
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "" {
			n.log = append(n.log, lines[i])
		}
	}
	return n
}

func (n notes) String() string {
	var b strings.Builder
	if len(n.pinned) > 0 {
		b.WriteString(pinnedHead + "\n" + strings.Join(n.pinned, "\n") + "\n\n")
	}
	for _, l := range n.log {
		b.WriteString(l + "\n")
	}
	return b.String()
}

// editNotes changes the notes file p as the note tool asks: text alone adds
// a dated line (pin: a pinned one); old, an exact part of one line, with
// text replaces that line (dated today, or pinned when it was or pin is
// set), without text removes it. It says what it did.
func editNotes(p, old, text string, pin bool) (string, error) {
	text = strings.Join(strings.Fields(redact(text)), " ")
	if text == "" && old == "" {
		return "", fmt.Errorf("empty note")
	}
	b, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	n := parseNotes(string(b))
	did, at := "noted", -1
	if pin {
		did = "pinned"
	}
	if old != "" {
		var in *[]string
		hits := 0
		for _, s := range []*[]string{&n.pinned, &n.log} {
			for i, l := range *s {
				if strings.Contains(l, old) {
					in, at = s, i
					hits++
				}
			}
		}
		switch {
		case hits == 0:
			return "", fmt.Errorf("no note contains %q", old)
		case hits > 1:
			return "", fmt.Errorf("%d notes contain %q: quote more of the one you mean", hits, old)
		}
		*in = slices.Delete(*in, at, at+1)
		if in != &n.pinned {
			at = -1
		}
		pin = pin || in == &n.pinned
		did = "replaced"
		if text == "" {
			did = "removed"
		}
	}
	switch {
	case text == "":
	case pin && at >= 0: // a pinned line keeps its place
		n.pinned = slices.Insert(n.pinned, at, "- "+text)
	case pin:
		n.pinned = append(n.pinned, "- "+text)
	default:
		n.log = append(n.log, "- "+time.Now().Format("2006-01-02")+" "+text)
	}
	if err := writeNotes(p, n.String()); err != nil {
		return "", err
	}
	return did, nil
}

// writeNotes replaces p with s atomically (a temp file renamed over it), 0600.
func writeNotes(p, s string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".notes-*")
	if err != nil {
		return err
	}
	_, err = f.WriteString(s)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), p)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// notesDir is the folder of the shown organization's server notes (the
// palette's Open server notes): its .desk/servers, else the old state one.
func (u *ui) notesDir() string {
	for _, n := range u.st.Tree {
		if n.Org == u.org && isInfraDir(n.Dir) {
			return filepath.Join(filepath.Dir(n.Dir), "servers")
		}
	}
	return filepath.Join(stateDir(), "notes")
}

// editPaneNotes opens server's notes file of tab t (the pane header's Edit
// notes), made with an empty Pinned section when it has none yet.
func editPaneNotes(t *guiTab, server string) {
	p := notesFile(t.Org, t.Dir, server)
	if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
		writeNotes(p, pinnedHead+"\n")
	}
	openLocal(p)
}

// notesFor gives server's notes as a <notes> block the first time this
// Claude process sees the server, else "": the pinned lines whole (up to
// maxPinned), then the newest dated ones that fit in maxNotes.
func (t *Tab) notesFor(server string) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.notesSent[server] {
		return ""
	}
	b, err := os.ReadFile(t.notesFile(server))
	n := parseNotes(string(b))
	if err != nil || len(n.pinned)+len(n.log) == 0 {
		return ""
	}
	if t.notesSent == nil {
		t.notesSent = map[string]bool{}
	}
	t.notesSent[server] = true
	pin := ""
	if len(n.pinned) > 0 {
		pin = strings.Join(n.pinned, "\n") + "\n"
		if len(pin) > maxPinned { // the first pinned facts are the most basic
			pin = pin[:strings.LastIndexByte(pin[:maxPinned], '\n')+1] + "…\n"
		}
		pin = pinnedHead + "\n" + pin + "\n"
	}
	log := ""
	if len(n.log) > 0 {
		log = strings.Join(n.log, "\n") + "\n"
	}
	if room := maxNotes - len(pin); len(log) > room { // the newest notes matter most
		log = log[len(log)-max(0, room):]
		log = "…\n" + log[strings.IndexByte(log, '\n')+1:]
	}
	return fmt.Sprintf("<notes server=%q>\n%s%s</notes>\n", server, pin, log)
}

// changesScript lists what changed on a server in the last $1 hours, read-only
// and tolerant of whatever tools the server lacks (GNU find/date assumed).
const changesScript = `H=$1
echo "== packages"
since=$(date -d "$H hours ago" '+%Y-%m-%d %H:%M:%S' 2>/dev/null)
zcat -f /var/log/dpkg.log* 2>/dev/null | awk -v d="$since" '($3=="install"||$3=="upgrade"||$3=="remove"||$3=="purge") && $1" "$2>=d' | sort | tail -40
rpm -qa --last 2>/dev/null | head -15
echo "== files changed under /etc"
find /etc -xdev -type f -newermt "$H hours ago" 2>/dev/null | head -60
echo "== services started, stopped, failed"
journalctl --since "$H hours ago" -q --no-pager -o short-iso _PID=1 2>/dev/null | grep -E 'Started|Stopped|Reloaded|Failed|failed' |
  awk '{ts=$1; sub(/^[^ ]+ [^ ]+ [^ ]+ /, ""); if (!($0 in n)) order[++k]=$0; n[$0]++; last[$0]=ts}
       END {for (i=1; i<=k; i++) {m=order[i]; printf "%s  %s%s\n", last[m], (n[m]>1 ? n[m] "x " : ""), m}}' | sort | tail -40
echo "== logins"
last -F -n 15 2>/dev/null | head -15
echo "== reboots"
last -x -F reboot shutdown -n 5 2>/dev/null | head -5
echo "== containers"
docker ps -a --format '{{.Names}}  {{.Status}}  {{.Image}}' 2>/dev/null | head -20
true`

// changes runs changesScript on pane p's server over the shared connection
// (not in the user's terminal: it's read-only and long), or in Go on the
// local host under localGo (changesLocal).
func (t *Tab) changes(p *Pane, hours int) toolResult {
	hours = max(1, min(720, hours))
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var b bytes.Buffer
	var err error
	if p.term.Host == "local" && localGo {
		b.WriteString(changesLocal(ctx, hours))
	} else {
		err = remoteSh(ctx, p.term.Host, p.dir, "sh -c "+shQuote(changesScript)+" changes "+fmt.Sprint(hours), nil, &b)
	}
	out := b.Bytes()
	audit(auditEntry{Org: t.org, Group: t.group, Host: p.name, Event: "command", By: "claude", Cmd: fmt.Sprintf("(changes tool, last %dh)", hours)})
	if err != nil && len(out) == 0 {
		return toolResult{Text: "changes: " + err.Error(), IsError: true}
	}
	return toolResult{Text: fmt.Sprintf("changes on %s in the last %dh:\n%s", p.name, hours, tailLines(string(out), 250, 30000))}
}
