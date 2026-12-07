package ui

import (
	"cmp"
	"embed"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/lfdominguez/desk/internal/infra"
	"github.com/lfdominguez/desk/internal/orgs"
)

// The Desk agent's setup wizards: scripts it follows to set desk up from the
// conversation (setup_status to plan and check, wizard for the script,
// config_set, org_add and secret_ask to write), so a newcomer never edits a
// file or opens Settings. Each script is wizards/<name>.md: its first line
// what it sets up, then its steps.

//go:embed wizards/*.md
var wizardFS embed.FS

// wizardNames are the wizards in the order wizard() lists them.
var wizardNames = []string{"quick_start", "organization", "github", "gitlab", "jira", "linear", "telegram", "servers", "workflow", "worktrees", "ide"}

// setupAsk is what "Set up desk" sends the Desk agent.
const setupAsk = "Run the quick start wizard."

// wizardText answers the wizard tool: name's script, or with no name the
// list, one line each.
func wizardText(name string) (string, error) {
	name = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(name)), "-", "_")
	if name == "" {
		var b strings.Builder
		b.WriteString("desk's setup wizards (wizard(name) gives the script):\n")
		for _, n := range wizardNames {
			s, _ := wizardFS.ReadFile("wizards/" + n + ".md")
			first, _, _ := strings.Cut(string(s), "\n")
			fmt.Fprintf(&b, "- %s: %s\n", n, first)
		}
		return b.String(), nil
	}
	if !slices.Contains(wizardNames, name) {
		return "", fmt.Errorf("no wizard %q; there are %s", name, strings.Join(wizardNames, ", "))
	}
	s, err := wizardFS.ReadFile("wizards/" + name + ".md")
	return "Wizard " + name + ": ask one question at a time (AskUserQuestion), write with the tools named, check with setup_status.\n\n" + string(s), err
}

// setupStatus answers setup_status, on the UI goroutine: what of desk is set
// up and what is missing, short, never a secret.
func (u *ui) setupStatus() string {
	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	switch ps := u.cl.profiles; {
	case ps == nil:
		line("Claude login: not checked yet (desk checks as it starts; Settings → General → Claude login → Check now).")
	default:
		var parts []string
		for _, k := range clSorted(ps, false) {
			p := ps[k]
			who := "default account"
			if k != "" {
				who = p.org + "'s profile"
			}
			parts = append(parts, who+": "+cmp.Or(p.why, "signed in"))
		}
		line("Claude login: %s.", strings.Join(parts, "; "))
	}
	raw, _ := orgs.LoadSettingsRaw()
	var fs []string
	for _, f := range orgs.Folders(u.root) {
		s := fmt.Sprintf("%s (depth %d", u.tilde(orgs.Expand(f.Path)), f.Depth)
		if f.All {
			s += ", every subfolder"
		}
		if f.Root {
			s += ", the folder is an org"
		}
		fs = append(fs, s+")")
	}
	def := ""
	if raw["folder"] == nil {
		def = " (desk's default: none set)"
	}
	line("Search folders%s: %s.", def, strings.Join(fs, "; "))
	var skipped []string
	for _, f := range orgs.Skipped(u.root) {
		skipped = append(skipped, f.Name)
	}
	line("Organizations: %s; folders that could be one: %s.", cmp.Or(strings.Join(u.orgList, ", "), "none"), cmp.Or(strings.Join(skipped, ", "), "none"))
	for _, o := range u.orgList {
		dir := orgs.Dir(u.root, o, "")
		c, err := orgs.Load(u.root, o)
		if err != nil {
			line("- %s (%s): its desk.toml doesn't read: %s", o, u.tilde(dir), firstLine(err.Error()))
			continue
		}
		acct := "your own Claude login"
		if a := orgs.Account(u.root, o); a != "" {
			acct = "Claude account " + a
		}
		srv := "servers: this machine only"
		if n := infra.HostCount(dir); n > 0 {
			srv = fmt.Sprintf("servers: %d in %s", n, u.tilde(infra.ServersFile(dir)))
		}
		line("- %s (%s, %s): accounts: %s; %s; workflow %s; worktrees %s.", o, u.tilde(dir), acct,
			cmp.Or(strings.Join(accountsText(c), ", "), "none"), srv, onOff(c.Workflow.On()), onOff(c.Git.Worktrees))
	}
	t := orgs.TelegramSettings()
	tg := "no bot token"
	if secretSet(t.Secret) {
		tg = "bot token set, " + map[bool]string{true: "paired", false: "not paired (send /start to the bot within 10 minutes of desk starting)"}[t.Chat != 0]
	}
	acct := "no app api_id"
	if t.APIID != 0 {
		acct = "not logged in"
		if _, err := os.Stat(orgs.TelegramSession()); err == nil {
			acct = "logged in"
		}
	}
	var mirrored []string
	for org, m := range t.Orgs {
		if m.Mirror != orgs.MirrorOff {
			mirrored = append(mirrored, org+" "+m.Mirror)
		}
	}
	slices.Sort(mirrored)
	line("Telegram: %s; your account for setup: %s; mirrored: %s.", tg, acct, cmp.Or(strings.Join(mirrored, ", "), "none"))
	line("IDE: Zed and ACP editors %s.", onOff(orgs.IDESettings().Zed))
	line("Cards on the board: %d.", u.count(""))
	return b.String()
}

func onOff(on bool) string { return map[bool]string{true: "on", false: "off"}[on] }

// secretSet says s points at a secret or holds one.
func secretSet(s orgs.Secret) bool {
	return s.Token != "" || s.TokenEnv != "" || s.TokenCmd != "" || s.Item != ""
}

// accountsText is c's accounts, one each: its kind, where, and whether it
// has a token.
func accountsText(c orgs.Config) []string {
	var out []string
	add := func(kind, where string, s orgs.Secret) {
		tok := "no token"
		if secretSet(s) {
			tok = "token"
		}
		out = append(out, strings.TrimSpace(kind+" "+where)+" ("+tok+")")
	}
	for _, a := range c.GitHub {
		add("GitHub", cmp.Or(a.Name, a.Host, strings.Join(a.Owners, " ")), a.Secret)
	}
	for _, a := range c.GitLab {
		add("GitLab", cmp.Or(a.Name, a.URL, strings.Join(a.Groups, " ")), a.Secret)
	}
	for _, a := range c.Jira {
		add("Jira", cmp.Or(a.Name, a.URL), a.Secret)
	}
	for _, a := range c.Linear {
		add("Linear", cmp.Or(a.Name, a.Workspace), a.Secret)
	}
	for _, a := range c.Bitbucket {
		add("Bitbucket", cmp.Or(a.Name, a.Workspace), a.Secret)
	}
	for _, a := range c.Nagios {
		add("Nagios", cmp.Or(a.Name, a.URL), a.Secret)
	}
	for _, v := range c.Vaults {
		out = append(out, "vault "+v.Name)
	}
	return out
}

// setupDesk is "Set up desk": the Desk agent's floating card open, asked to
// run the quick start wizard.
func (u *ui) setupDesk() {
	id := u.deskCard()
	if !u.float.open && u.view != "sess:"+id {
		u.floatToggle()
	}
	u.send(id, setupAsk)
}
