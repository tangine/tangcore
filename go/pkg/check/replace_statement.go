//ff:func feature=check type=util control=sequence
//ff:what replaceStatement — keep the source marker, indentation, BOM, trailing whitespace and newline
package check

import (
	"bytes"
	"regexp"
)

var statementPrefix = regexp.MustCompile("^[ \\t]*(?:-|[0-9]+\\.)[ \\t]+")

func replaceStatement(raw []byte, text string) []byte {
	prefix := statementPrefix.Find(raw)
	if bytes.HasPrefix(raw, []byte("\xef\xbb\xbf")) {
		prefix = raw[:3]
	}
	tail := bytes.TrimRight(raw, " \t\r\n")
	b := bytes.NewBuffer(nil)
	b.Write(prefix)
	b.WriteString(text)
	b.Write(raw[len(tail):])
	return b.Bytes()
}
