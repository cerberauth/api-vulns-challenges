package serve

import (
	"fmt"
	"regexp"
	"strings"
)

type entry map[string]string

var directory = []entry{
	{"objectClass": "person", "uid": "alice", "mail": "alice@example.com", "role": "user"},
	{"objectClass": "person", "uid": "bob", "mail": "bob@example.com", "role": "user"},
	{"objectClass": "person", "uid": "admin", "mail": "admin@example.com", "role": "admin"},
	{"objectClass": "service", "uid": "backup", "mail": "backup@example.com", "role": "service"},
}

// filter is a parsed LDAP search filter (RFC 4515).
type filter struct {
	op       byte // '&', '|', '!' or '=' for an item
	children []*filter
	attr     string
	pattern  string
}

// parseFilter parses an LDAP search filter, returning an error for malformed
// input the way a directory server answers "Bad search filter".
func parseFilter(s string) (*filter, error) {
	f, rest, err := parseOne(s)
	if err != nil {
		return nil, err
	}
	if rest != "" {
		return nil, fmt.Errorf("LDAP: Bad search filter: unexpected trailing data %q", rest)
	}
	return f, nil
}

func parseOne(s string) (*filter, string, error) {
	if !strings.HasPrefix(s, "(") {
		return nil, "", fmt.Errorf("LDAP: Bad search filter: expected '(' at %q", s)
	}
	s = s[1:]
	if s == "" {
		return nil, "", fmt.Errorf("LDAP: Bad search filter: unexpected end of filter")
	}
	switch s[0] {
	case '&', '|', '!':
		f := &filter{op: s[0]}
		s = s[1:]
		for strings.HasPrefix(s, "(") {
			child, rest, err := parseOne(s)
			if err != nil {
				return nil, "", err
			}
			f.children = append(f.children, child)
			s = rest
		}
		if !strings.HasPrefix(s, ")") {
			return nil, "", fmt.Errorf("LDAP: Bad search filter: expected ')' at %q", s)
		}
		if len(f.children) == 0 || (f.op == '!' && len(f.children) != 1) {
			return nil, "", fmt.Errorf("LDAP: Bad search filter: invalid operand count for '%c'", f.op)
		}
		return f, s[1:], nil
	}
	end := strings.Index(s, ")")
	if end < 0 {
		return nil, "", fmt.Errorf("LDAP: Bad search filter: missing ')'")
	}
	attr, pattern, ok := strings.Cut(s[:end], "=")
	if !ok || attr == "" {
		return nil, "", fmt.Errorf("LDAP: Bad search filter: invalid item %q", s[:end])
	}
	return &filter{op: '=', attr: attr, pattern: pattern}, s[end+1:], nil
}

func (f *filter) match(e entry) bool {
	switch f.op {
	case '&':
		for _, c := range f.children {
			if !c.match(e) {
				return false
			}
		}
		return true
	case '|':
		for _, c := range f.children {
			if c.match(e) {
				return true
			}
		}
		return false
	case '!':
		return !f.children[0].match(e)
	}
	v, ok := e[f.attr]
	if !ok {
		return false
	}
	if f.pattern == "*" {
		return true
	}
	re := regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(unescapeLDAP(f.pattern)), `\*`, ".*") + "$")
	return re.MatchString(v)
}

func unescapeLDAP(s string) string {
	return regexp.MustCompile(`\\([0-9a-fA-F]{2})`).ReplaceAllStringFunc(s, func(m string) string {
		var b byte
		fmt.Sscanf(m[1:], "%02x", &b)
		return string(rune(b))
	})
}

// escapeLDAP escapes a value for use in a search filter (RFC 4515 §3).
func escapeLDAP(s string) string {
	return strings.NewReplacer(`\`, `\5c`, "*", `\2a`, "(", `\28`, ")", `\29`, "\x00", `\00`).Replace(s)
}

func searchDirectory(q string) ([]entry, error) {
	f, err := parseFilter(q)
	if err != nil {
		return nil, err
	}
	out := []entry{}
	for _, e := range directory {
		if f.match(e) {
			out = append(out, e)
		}
	}
	return out, nil
}
