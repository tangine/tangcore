//ff:func feature=custom type=test-helper control=iteration dimension=1
//ff:what diagCodes — 시험용: 진단마다 "상대경로:줄:열 코드"를 뽑는다(경로는 root 기준, 슬래시)
package custom

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// diagCodes returns "file:line:col code" for every diagnostic, the file
// relative to root with slashes, for comparing in tests.
func diagCodes(root string, diags []diagnostic.Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		rel := strings.TrimPrefix(filepath.ToSlash(strings.TrimPrefix(d.File, root)), "/")
		out = append(out, fmt.Sprintf("%s:%d:%d %s", rel, d.Line, d.Col, d.Code))
	}
	return out
}
