package orgs

import (
	"reflect"
	"strconv"
	"strings"
)

// Known says key, a dotted path as the Desk agent's config_set takes it
// (git.worktrees, jira.0.url, telegram.orgs.Acme.mirror), is one desk reads:
// in settings.toml with inSettings, else in an organization's desk.toml. A
// number picks a list's entry; a map takes any name.
func Known(inSettings bool, key string) bool {
	t := reflect.TypeFor[Config]()
	if inSettings {
		t = reflect.TypeFor[settings]()
	}
	return known(t, strings.Split(key, "."))
}

func known(t reflect.Type, path []string) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if len(path) == 0 {
		return true
	}
	switch t.Kind() {
	case reflect.Slice, reflect.Array:
		if _, err := strconv.Atoi(path[0]); err != nil {
			return false
		}
		return known(t.Elem(), path[1:])
	case reflect.Map:
		return known(t.Elem(), path[1:])
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("toml"), ",")
			if f.Anonymous && name == "" {
				if known(f.Type, path) {
					return true
				}
				continue
			}
			if name == path[0] {
				return known(f.Type, path[1:])
			}
		}
	}
	return false
}
