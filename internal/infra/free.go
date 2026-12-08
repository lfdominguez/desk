package infra

import (
	"regexp"
	"strings"
)

// freeRein says the organization's [approvals] free_rein is on: commands run
// unasked unless they remove something or are critical (critical).
func (o *orgConfig) freeRein() bool { return o != nil && o.Approvals.FreeRein }

// destructive spots commands that remove, destroy or stop something, or touch
// what keeps a machine reachable. ponytail: a word list, not a shell parser;
// it errs towards asking (a "grep halt" asks too).
var destructive = regexp.MustCompile(`(?i)\b(rm|rmdir|unlink|shred|wipefs|mkfs\S*|fdisk|sfdisk|parted|dd|truncate|userdel|groupdel|deluser|delgroup|reboot|shutdown|poweroff|halt|kill|pkill|killall)\b` +
	`|\bsystemctl\s+(?:--\S+\s+)*(stop|restart|disable|mask|kill|reboot|poweroff|halt|isolate)\b|\bservice\s+\S+\s+(stop|restart)\b` +
	`|\b(apt|apt-get|yum|dnf|zypper|apk|pacman|snap|pip3?|npm|gem|brew)\s+(?:-\S+\s+)*(remove|purge|autoremove|uninstall|erase|del|-R\S*)\b` +
	`|\bdocker\s+(?:compose\s+)?(?:\S+\s+)?(rm|rmi|kill|stop|down|prune)\b|\bkubectl\s+(?:\S+\s+)*?(delete|drain|cordon|replace\s+--force)\b` +
	`|\bhelm\s+(uninstall|delete|rollback)\b|\b(terraform|tofu)\s+(?:-\S+\s+)*(destroy|apply|import|state\s+rm)\b|\bpulumi\s+(destroy|up)\b` +
	`|\b(aws|gcloud|az|doctl)\b.*\b(delete|terminate|remove|rm|purge|destroy)\b` +
	`|\bgit\s+(reset\s+--hard|clean|push\b.*(\s-f\b|--force))|\bcrontab\s+-r\b|\bfind\b.*\s-delete\b` +
	`|\biptables\s+(?:-t\s+\S+\s+)?-[FXD]|\bnft\s+(flush|delete)\b|\bufw\s+(delete|reset|disable)\b` +
	`|\b(drop|truncate)\s+(table|database|schema|index|user|role)\b|\bdelete\s+from\b|\bflushall\b|\bflushdb\b`)

// overwrite is a redirection that replaces a file (> but not >>), /dev/null aside.
var overwrite = regexp.MustCompile(`(?:^|[^0-9&>])>\s*([^&\s>][^\s;|&]*)`)

// critical says why a command must be confirmed under free rein ("" = run it):
// Claude marked it critical, it removes or stops something, or it overwrites
// a file.
func critical(effect, cmd string) string {
	if effect == "critical" {
		return "Claude marked it as critical"
	}
	if m := destructive.FindString(cmd); m != "" {
		return "removes or stops something: " + strings.TrimSpace(m)
	}
	for _, m := range overwrite.FindAllStringSubmatch(cmd, -1) {
		if m[1] != "/dev/null" {
			return "overwrites " + m[1]
		}
	}
	return ""
}

// runWhy is why the run tool asks the user about cmd ("" = it runs).
func runWhy(o *orgConfig, effect, cmd string) string {
	if o.freeRein() {
		return critical(effect, cmd)
	}
	return needsApproval(effect, cmd)
}

// keysWhy is why send_keys asks: anything not read, or under free rein only
// what Claude marks critical.
func keysWhy(o *orgConfig, effect string) string {
	switch {
	case effect == "critical":
		return "Claude marked these keys as critical"
	case effect != "read" && !o.freeRein():
		return "Claude marked these keys as a write"
	}
	return ""
}

// freeReinPrompt tells the infra Claude how free rein changes its approvals;
// "" when off.
func freeReinPrompt(o *orgConfig) string {
	if !o.freeRein() {
		return ""
	}
	return "\n\nFREE REIN is on for this organization: your run and send_keys calls go through without the user's approval, " +
		"except ones that remove or destroy something (files, data, packages, users, containers, cloud resources), stop or restart " +
		"a service, reboot, or change what keeps a machine reachable (firewall, network, SSH); mark those effect \"critical\" " +
		"and they wait for the user. Nobody checks the rest before it runs, so take more care, not less: look before you change, " +
		"keep backups of what you edit, and say what you did. File edits and secrets still ask."
}
