//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what tangdownDocBlocks — test helper: extract the fenced code blocks of a spec document that hold a whole tangdown example
package ko

import "strings"

// tangdownDocBlocks returns the content of every fenced code block in src that
// contains the given subject header (a complete example document), so the
// examples embedded in TANGEUL.*.md can be encoded on their own.
func tangdownDocBlocks(src, subjectHeader string) []string {
	var blocks []string
	var cur []string
	inFence := false
	for _, ln := range strings.Split(src, "\n") {
		fence := strings.HasPrefix(strings.TrimSpace(ln), "```")
		body := strings.Join(cur, "\n") + "\n"
		if fence && inFence && strings.Contains(body, subjectHeader) {
			blocks = append(blocks, body)
		}
		if fence {
			inFence, cur = !inFence, nil
			continue
		}
		cur = append(cur, ln)
	}
	return blocks
}
