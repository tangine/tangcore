//ff:func feature=custom type=util control=iteration dimension=1
//ff:what goFile.generated — package 절 앞 원문에 yongl import 생성 표식(generatedMarker) 줄이 그대로 있는지
package custom

import "strings"

// generated reports whether a line of f before its package clause is
// exactly generatedMarker, where Go puts the generated-file line. The
// source text is read because the files are parsed without comments.
// Only that exact text counts; another generator's line does not.
func (f goFile) generated() bool {
	head := f.src[:f.fset.Position(f.ast.Package).Offset]
	for _, line := range strings.Split(string(head), "\n") {
		if strings.TrimSuffix(line, "\r") == generatedMarker {
			return true
		}
	}
	return false
}
