//ff:func feature=custom type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(Go host 함수 진단 코드 TSP·TSV)의 코드 전부를 돌려준다
package custom

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of the Go host function check
// from codes.yaml, the single source of the codes: TSP-* (placement,
// reading, Go syntax) then TSV-* (package, Funcs registry, I/O and
// database rules), with summaries, explanations, examples and fixes.
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
