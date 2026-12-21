//ff:func feature=tangdown type=parser control=sequence
//ff:what lineText — the newline-excluded text of one source line, without a leading BOM on line 1
package scan

import "strings"

// lineText returns src[off:end] as the line's Text; for line 1 (no == 1) a
// leading UTF-8 BOM is dropped — it stays in the line's span, but it is not text.
func lineText(src []byte, off, end, no int) string {
	text := string(src[off:end])
	if no == 1 {
		text = strings.TrimPrefix(text, "\ufeff")
	}
	return text
}
