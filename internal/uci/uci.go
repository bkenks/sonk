// Package uci parses OpenWrt UCI config files such as /etc/config/dhcp.
package uci

import (
	"bufio"
	"bytes"
	"strings"
)

// Section is one "config <type> [name]" block and the options under it.
type Section struct {
	Type string
	Name string
	// Options maps each key to its values in file order: one for an
	// "option" line, one per line for "list".
	Options map[string][]string
}

// Get returns the first value of key, or "" if it is not set.
func (s Section) Get(key string) string {
	if vals := s.Options[key]; len(vals) > 0 {
		return vals[0]
	}
	return ""
}

// Values returns every value of key.
func (s Section) Values(key string) []string {
	return s.Options[key]
}

// Parse reads the sections of a UCI file. Lines it does not recognise, and
// options that appear before the first section, are skipped.
func Parse(data []byte) ([]Section, error) {
	var sections []Section

	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		keyword, rest := cut(sc.Text())
		switch keyword {
		case "config":
			typ, name := cut(rest)
			if typ == "" {
				continue
			}
			sections = append(sections, Section{
				Type:    unquote(typ),
				Name:    unquote(name),
				Options: map[string][]string{},
			})
		case "option", "list":
			key, val := cut(rest)
			if key == "" || len(sections) == 0 {
				continue
			}
			cur := sections[len(sections)-1]
			cur.Options[key] = append(cur.Options[key], unquote(val))
		}
	}
	return sections, sc.Err()
}

// Count returns how many sections have the given type.
func Count(sections []Section, typ string) int {
	n := 0
	for _, s := range sections {
		if s.Type == typ {
			n++
		}
	}
	return n
}

// cut splits s into its first whitespace-separated word and the rest.
func cut(s string) (first, rest string) {
	s = strings.TrimSpace(s)
	i := strings.IndexAny(s, " \t")
	if i < 0 {
		return s, ""
	}
	return s[:i], strings.TrimSpace(s[i:])
}

// unquote strips one pair of matching single or double quotes.
func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}
