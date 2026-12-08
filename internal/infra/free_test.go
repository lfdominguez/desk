package infra

import (
	"strings"
	"testing"

	deskorgs "github.com/lfdominguez/desk/internal/orgs"
)

// TestFreeRein: off, every write asks; on, only what removes something, stops
// it, overwrites a file or Claude marks critical asks, and the prompt says so.
func TestFreeRein(t *testing.T) {
	off, on := &orgConfig{}, &orgConfig{Approvals: deskorgs.Approvals{FreeRein: true}}
	if runWhy(off, "write", "apt install nginx") == "" || keysWhy(off, "write") == "" || freeReinPrompt(off) != "" || freeReinPrompt(nil) != "" {
		t.Fatal("off: writes run unasked, or a prompt")
	}
	for cmd, ask := range map[string]bool{
		"apt install -y nginx":                     false,
		"sed -i 's/a/b/' /etc/app.conf":            false,
		"systemctl reload nginx":                   false,
		"mkdir -p /srv/app && cp a.conf /srv/app/": false,
		"echo ok >> /var/log/app.log":              false,
		"ls > /dev/null":                           false,
		"kubectl apply -f app.yaml":                false,
		"rm -rf /tmp/build":                        true,
		"sudo systemctl restart nginx":             true,
		"apt-get purge nginx":                      true,
		"docker compose down":                      true,
		"kubectl -n web delete pod api-1":          true,
		"terraform destroy":                        true,
		"aws s3 rm s3://bucket/key":                true,
		"git push --force origin main":             true,
		"find /var/tmp -name '*.log' -delete":      true,
		"iptables -F":                              true,
		"psql -c 'DROP TABLE users'":               true,
		"echo x > /etc/hosts":                      true,
		"sudo reboot":                              true,
	} {
		if got := runWhy(on, "write", cmd); (got != "") != ask {
			t.Errorf("%q: asks %q, want %v", cmd, got, ask)
		}
	}
	if runWhy(on, "critical", "ls") == "" || keysWhy(on, "critical") == "" || keysWhy(on, "write") != "" || keysWhy(off, "read") != "" {
		t.Error("critical not asked, or keys asked under free rein")
	}
	if p := freeReinPrompt(on); !strings.Contains(p, "FREE REIN") || !strings.Contains(p, `"critical"`) {
		t.Errorf("prompt %q", p)
	}
}
