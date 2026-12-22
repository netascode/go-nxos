package nxos

import (
	"bytes"
	"strings"
)

// htmlEscapes maps the \u escapes that encoding/json adds for HTML safety to the characters they stand for.
var htmlEscapes = map[string]string{
	"u0026": "&",
	"u003c": "<",
	"u003e": ">",
	"u2028": "\u2028",
	"u2029": "\u2029",
}

// unescapeHTML replaces the \u escapes that encoding/json uses for &, <, >, U+2028 and U+2029 in a JSON
// document with the characters themselves, which is equivalent JSON. SJSON (and therefore Body.Set)
// marshals strings with encoding/json whenever they contain a quote, a backslash or a non-ASCII character,
// but NX-API does not decode \u escapes: it stores them literally, so a value such as `a&"b"` would be
// stored as `a\u0026"b"`.
func unescapeHTML(b []byte) []byte {
	if !bytes.Contains(b, []byte(`\u`)) {
		return b
	}
	var buf bytes.Buffer
	buf.Grow(len(b))
	for i := 0; i < len(b); i++ {
		if b[i] != '\\' || i+1 >= len(b) {
			buf.WriteByte(b[i])
			continue
		}
		// Copy any other escape sequence as a whole, so the backslash of an escaped backslash is not taken
		// as the start of a \u escape
		if i+6 <= len(b) {
			if r, ok := htmlEscapes[strings.ToLower(string(b[i+1:i+6]))]; ok {
				buf.WriteString(r)
				i += 5
				continue
			}
		}
		buf.Write(b[i : i+2])
		i++
	}
	return buf.Bytes()
}
