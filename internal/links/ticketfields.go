package links

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strings"

	adf "github.com/nyactl/go-adf"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// Fields is an Edit: each field changes only when given.
type Fields struct {
	Title, Body string
	Assignee    string   // "me", "none", or a person by name or email
	Priority    string   // by the tracker's name: Jira's (High…), Linear's (Urgent, High, Medium, Low, None)
	Add, Remove []string // labels to add and to take off
}

// people says f changes more than the title and description: only Jira
// and Linear do that here. ponytail: GitHub and GitLab issues' assignees
// and labels when someone leans on them.
func (f Fields) people() bool {
	return f.Assignee != "" || f.Priority != "" || len(f.Add)+len(f.Remove) > 0
}

func (f Fields) trim() Fields {
	f.Title, f.Body, f.Assignee, f.Priority = strings.TrimSpace(f.Title), strings.TrimSpace(f.Body), strings.TrimSpace(f.Assignee), strings.TrimSpace(f.Priority)
	return f
}

// person is someone a ticket can be assigned to.
type person struct{ id, name, email string }

// pickPerson is who's id among ps: the one whose name or email is who,
// else the only one there is; several or none is an error naming them.
func pickPerson(who string, ps []person) (string, error) {
	for _, p := range ps {
		if strings.EqualFold(p.name, who) || strings.EqualFold(p.email, who) {
			return p.id, nil
		}
	}
	if len(ps) == 1 {
		return ps[0].id, nil
	}
	if len(ps) == 0 {
		return "", fmt.Errorf("nobody called %s can take it", who)
	}
	var names []string
	for _, p := range ps[:min(len(ps), 10)] {
		names = append(names, p.name)
	}
	return "", fmt.Errorf("%s could be: %s; say which", who, strings.Join(names, ", "))
}

func editJira(ctx context.Context, l kanban.Link, f Fields, cfg orgs.Config) error {
	ji, err := jiraOf(ctx, l, cfg)
	if err != nil {
		return err
	}
	fs := map[string]any{}
	if f.Title != "" {
		fs["summary"] = f.Title
	}
	if f.Body != "" {
		d, err := adf.FromMarkdown(f.Body)
		if err != nil {
			return fmt.Errorf("description: %w", err)
		}
		fs["description"] = d
	}
	if f.Priority != "" {
		fs["priority"] = map[string]string{"name": f.Priority}
	}
	if f.Assignee != "" {
		id, err := ji.person(ctx, f.Assignee)
		if err != nil {
			return err
		}
		fs["assignee"] = nil
		if id != "" {
			fs["assignee"] = map[string]string{"accountId": id}
		}
	}
	in := map[string]any{"fields": fs}
	var ops []map[string]string
	for _, x := range f.Add {
		ops = append(ops, map[string]string{"add": x})
	}
	for _, x := range f.Remove {
		ops = append(ops, map[string]string{"remove": x})
	}
	if ops != nil {
		in["update"] = map[string]any{"labels": ops}
	}
	return doJSON(ctx, "PUT", ji.issue, ji.a, in, nil)
}

// person is who's account id ("" for "none"): "me", or someone the issue
// can be assigned to by name or email.
func (ji jiraTicket) person(ctx context.Context, who string) (string, error) {
	switch strings.ToLower(who) {
	case "none":
		return "", nil
	case "me":
		return jiraMe(ctx, ji.base, ji.a)
	}
	var us []struct {
		ID    string `json:"accountId"`
		Name  string `json:"displayName"`
		Email string `json:"emailAddress"`
	}
	q := url.Values{"issueKey": {ji.key}, "query": {who}}
	if err := getJSON(ctx, ji.base+"/rest/api/3/user/assignable/search?"+q.Encode(), ji.a, &us); err != nil {
		return "", err
	}
	var ps []person
	for _, u := range us {
		ps = append(ps, person{u.ID, u.Name, u.Email})
	}
	return pickPerson(who, ps)
}

// linearPriority is Linear's priority number by its name.
var linearPriority = map[string]int{"none": 0, "no priority": 0, "urgent": 1, "high": 2, "medium": 3, "normal": 3, "low": 4}

func editLinear(ctx context.Context, l kanban.Link, f Fields, cfg orgs.Config) error {
	t, err := linearOf(ctx, l, cfg)
	if err != nil {
		return err
	}
	in := map[string]any{}
	if f.Title != "" {
		in["title"] = f.Title
	}
	if f.Body != "" {
		in["description"] = f.Body
	}
	if f.Priority != "" {
		p, ok := linearPriority[strings.ToLower(f.Priority)]
		if !ok {
			return fmt.Errorf("Linear's priorities are Urgent, High, Medium, Low and None, not %s", f.Priority)
		}
		in["priority"] = p
	}
	if f.Assignee != "" {
		id, err := t.person(ctx, f.Assignee)
		if err != nil {
			return err
		}
		in["assigneeId"] = nil
		if id != "" {
			in["assigneeId"] = id
		}
	}
	if len(f.Add)+len(f.Remove) > 0 {
		add, rm, err := t.labels(ctx, f.Add, f.Remove)
		if err != nil {
			return err
		}
		in["addedLabelIds"], in["removedLabelIds"] = add, rm
	}
	var v struct {
		IssueUpdate struct{ Success bool } `json:"issueUpdate"`
	}
	err = gql(ctx, t.a, `mutation($id: String!, $in: IssueUpdateInput!) { issueUpdate(id: $id, input: $in) { success } }`,
		map[string]any{"id": t.ID, "in": in}, &v)
	if err == nil && !v.IssueUpdate.Success {
		err = fmt.Errorf("linear didn't change %s", l.Ref)
	}
	return err
}

// person is who's Linear user id ("" for "none"): "me", or a user by name or email.
func (t linearTicket) person(ctx context.Context, who string) (string, error) {
	if strings.EqualFold(who, "none") {
		return "", nil
	}
	var v struct {
		Viewer struct{ ID string } `json:"viewer"`
		Users  struct {
			Nodes []struct{ ID, Name, DisplayName, Email string } `json:"nodes"`
		} `json:"users"`
	}
	err := gql(ctx, t.a, `query($q: String!) { viewer { id } users(first: 20, filter: { or: [{ name: { containsIgnoreCase: $q } },
		{ displayName: { containsIgnoreCase: $q } }, { email: { eqIgnoreCase: $q } }] }) { nodes { id name displayName email } } }`,
		map[string]any{"q": who}, &v)
	if err != nil || strings.EqualFold(who, "me") {
		return v.Viewer.ID, err
	}
	var ps []person
	for _, u := range v.Users.Nodes {
		ps = append(ps, person{u.ID, u.Name, u.Email})
		if strings.EqualFold(u.DisplayName, who) {
			return u.ID, nil
		}
	}
	return pickPerson(who, ps)
}

// labels are the ids of the labels named add and rm, the team's or the
// workspace's; a name it has none of is an error naming those it has.
func (t linearTicket) labels(ctx context.Context, add, rm []string) ([]string, []string, error) {
	var v struct {
		IssueLabels struct {
			Nodes []struct{ ID, Name string } `json:"nodes"`
		} `json:"issueLabels"`
	}
	err := gql(ctx, t.a, `query($team: ID!) { issueLabels(first: 250, filter: { or: [{ team: { id: { eq: $team } } }, { team: { null: true } }] }) { nodes { id name } } }`,
		map[string]any{"team": t.Team.ID}, &v)
	if err != nil {
		return nil, nil, err
	}
	ids := func(names []string) ([]string, error) {
		out := []string{}
		for _, n := range names {
			i := slices.IndexFunc(v.IssueLabels.Nodes, func(x struct{ ID, Name string }) bool { return strings.EqualFold(x.Name, n) })
			if i < 0 {
				var have []string
				for _, x := range v.IssueLabels.Nodes {
					have = append(have, x.Name)
				}
				return nil, fmt.Errorf("%s's team has no label %s; it has: %s", t.Identifier, n, strings.Join(have, ", "))
			}
			out = append(out, v.IssueLabels.Nodes[i].ID)
		}
		return out, nil
	}
	a, err := ids(add)
	if err != nil {
		return nil, nil, err
	}
	r, err := ids(rm)
	return a, r, err
}

// note is a comment on a ticket.
type note struct{ who, when, text string }

// notesMax is how many of the latest comments Read gives.
const notesMax = 10

// people is ticket l's assignee and latest comments as Read's lines.
func people(ctx context.Context, l kanban.Link, cfg orgs.Config) (string, error) {
	var who string
	var ns []note
	switch l.Kind {
	case KindJira:
		ji, err := jiraOf(ctx, l, cfg)
		if err != nil {
			return "", err
		}
		var v struct {
			Fields struct {
				Assignee *struct{ DisplayName string } `json:"assignee"`
				Comment  struct {
					Comments []struct {
						Author        struct{ DisplayName string } `json:"author"`
						Created, Body string                       // API v2: the body as wiki text
					} `json:"comments"`
				} `json:"comment"`
			} `json:"fields"`
		}
		if err := getJSON(ctx, ji.base+"/rest/api/2/issue/"+url.PathEscape(ji.key)+"?fields=assignee,comment", ji.a, &v); err != nil {
			return "", err
		}
		if v.Fields.Assignee != nil {
			who = v.Fields.Assignee.DisplayName
		}
		for _, c := range v.Fields.Comment.Comments {
			ns = append(ns, note{c.Author.DisplayName, c.Created, c.Body})
		}
	case KindLinear:
		t, err := linearOf(ctx, l, cfg)
		if err != nil {
			return "", err
		}
		var v struct {
			Issue struct {
				Assignee *struct{ Name string } `json:"assignee"`
				Comments struct {
					Nodes []struct {
						Body, CreatedAt string
						User            *struct{ Name string }
					} `json:"nodes"`
				} `json:"comments"`
			} `json:"issue"`
		}
		// ponytail: its first 50 comments; page when a ticket has more.
		if err := gql(ctx, t.a, `query($id: String!) { issue(id: $id) { assignee { name } comments(first: 50) { nodes { body createdAt user { name } } } } }`,
			map[string]any{"id": t.ID}, &v); err != nil {
			return "", err
		}
		if v.Issue.Assignee != nil {
			who = v.Issue.Assignee.Name
		}
		for _, c := range v.Issue.Comments.Nodes {
			n := note{"someone", c.CreatedAt, c.Body}
			if c.User != nil {
				n.who = c.User.Name
			}
			ns = append(ns, n)
		}
	case KindGitHubIssue, KindGitLabIssue:
		is, err := openIssue(ctx, l, cfg)
		if err != nil {
			return "", err
		}
		who = strings.Join(is.who, ", ")
		if ns, err = issueNotes(ctx, l, is); err != nil {
			return "", err
		}
	default:
		return "", notTicket(l)
	}
	sort.SliceStable(ns, func(i, j int) bool { return ns[i].when < ns[j].when })
	s := "\nAssigned to: " + cmp.Or(who, "nobody")
	if len(ns) > notesMax {
		s += fmt.Sprintf("\nThe latest %d of its %d comments:", notesMax, len(ns))
		ns = ns[len(ns)-notesMax:]
	} else if len(ns) > 0 {
		s += "\nComments:"
	}
	for _, n := range ns {
		s += fmt.Sprintf("\n- %s, %s: %s", n.who, n.when[:min(len(n.when), 10)], clipNote(n.text))
	}
	return s, nil
}

// issueNotes is a GitHub or GitLab issue's comments, without GitLab's
// system notes. ponytail: GitHub's first 100, GitLab's latest 50.
func issueNotes(ctx context.Context, l kanban.Link, is issue) ([]note, error) {
	var ns []note
	if l.Kind == KindGitHubIssue {
		var v []struct {
			User      struct{ Login string }
			Body      string
			CreatedAt string `json:"created_at"`
		}
		err := getJSON(ctx, is.api+"/comments?per_page=100", is.a, &v)
		for _, c := range v {
			ns = append(ns, note{c.User.Login, c.CreatedAt, c.Body})
		}
		return ns, err
	}
	var v []struct {
		Author    struct{ Username string }
		Body      string
		CreatedAt string `json:"created_at"`
		System    bool
	}
	err := getJSON(ctx, is.api+"/notes?sort=desc&order_by=created_at&per_page=50", is.a, &v)
	for _, c := range v {
		if !c.System {
			ns = append(ns, note{c.Author.Username, c.CreatedAt, c.Body})
		}
	}
	return ns, err
}

// clipNote keeps a comment to a line's worth for a prompt.
func clipNote(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 500 {
		return string(r[:500]) + "…"
	}
	return s
}

// searchMax is how many tickets each account's search gives.
const searchMax = 25

// Search is the tickets of cfg's Jira and Linear accounts that text
// matches (Jira's text ~, Linear's search), whatever their status or
// assignee, or those Jira query jql finds; the first searchMax of each
// account. ponytail: no GitHub or GitLab issues' search; add it when one
// leans on it.
func Search(ctx context.Context, cfg orgs.Config, text, jql string) ([]Ticket, error) {
	text, jql = strings.TrimSpace(text), strings.TrimSpace(jql)
	if text == "" && jql == "" {
		return nil, fmt.Errorf("say what to look for: text, or jql for Jira")
	}
	if jql == "" {
		jql = `text ~ "` + strings.ReplaceAll(text, `"`, `\"`) + `" ORDER BY updated DESC`
	}
	var out []Ticket
	var errs []error
	for _, j := range cfg.Jira {
		ts, err := jiraSearch(ctx, j, cfg, jql, searchMax)
		out, errs = append(out, ts...), append(errs, err)
	}
	for _, a := range cfg.Linear {
		if text == "" || a.Secret == (orgs.Secret{}) {
			continue
		}
		ts, err := linearSearch(ctx, a, cfg, text)
		out, errs = append(out, ts...), append(errs, err)
	}
	return out, errors.Join(errs...)
}

func linearSearch(ctx context.Context, acct orgs.Linear, cfg orgs.Config, text string) ([]Ticket, error) {
	a, err := linear(ctx, cfg, acct, acct.Name)
	if err != nil {
		return nil, err
	}
	var v struct {
		SearchIssues struct {
			Nodes []struct {
				Identifier, Title, URL string
				State                  linearState
				Team                   struct{ Key string }
			}
		} `json:"searchIssues"`
	}
	q := fmt.Sprintf(`query($q: String!) { searchIssues(term: $q, first: %d) { nodes { identifier title url state { name } team { key } } } }`, searchMax)
	if err := gql(ctx, a, q, map[string]any{"q": text}, &v); err != nil {
		return nil, err
	}
	var out []Ticket
	for _, i := range v.SearchIssues.Nodes {
		if len(acct.Teams) == 0 || slices.Contains(acct.Teams, i.Team.Key) {
			out = append(out, Ticket{i.Team.Key, i.Identifier, i.Title, i.State.Name, i.URL})
		}
	}
	return out, nil
}
