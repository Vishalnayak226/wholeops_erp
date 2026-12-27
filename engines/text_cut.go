// Cutting free text to a size (item 678.1). Go cuts a string by bytes, so a
// plain s[:60] can end in the middle of a character such as a curly quote or a
// Hindi letter. PostgreSQL refuses the whole row for that one broken character:
// a settings save at a client lost its audit entry this way. Every cut of text
// a person, a provider or an error wrote goes through CutText.
package engines

import (
	"strings"
	"unicode/utf8"
)

// storableText drops what a PostgreSQL text column refuses: bytes that are not
// UTF-8, and the NUL character. Any other text comes back unchanged.
func storableText(s string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "")
}

// CutText returns s in at most max bytes, ending on a whole character and safe
// to store.
func CutText(s string, max int) string {
	s = storableText(s)
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max]
}
