package core

import "strings"

// wordsFromAttributeValues splits LDAP attribute values on spaces.
// Empty value lists are a no-op (never indexed), which avoids the
// "index out of range [0] with length 0" panic from #1 when an
// entry has no values for the requested attribute.
func wordsFromAttributeValues(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		out = append(out, strings.Split(v, " ")...)
	}
	return out
}
