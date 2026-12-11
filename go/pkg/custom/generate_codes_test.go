//ff:func feature=custom type=test-helper control=iteration dimension=1
//ff:what generateCodes — 시험용: codes.yaml의 살아 있는 코드를 codes_gen.go 내용으로 만든다(gofmt). 생성물이 낡았는지 비교한다
package custom

import (
	"bytes"
	"fmt"
	"go/format"
)

// generateCodes returns the source codes_gen.go must hold for package
// pkg: one constant per live code (retired codes get none), named by
// Name and commented with Summary, in the order of infos. The test
// compares it with the file; regenerate by writing this output.
func generateCodes(pkg string, infos []CodeInfo) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated from codes.yaml by generateCodes (generate_codes_test.go). DO NOT EDIT.\n\npackage %s\n\n", pkg)
	b.WriteString("// Diagnostic codes, generated from codes.yaml: the single source of each\n")
	b.WriteString("// code's summary, legacy names, explanation and examples (CodeInfos;\n")
	b.WriteString("// yongl explain <code>). The level follows the kind letter (codeLevel).\n")
	b.WriteString("const (\n")
	for _, c := range infos {
		if c.Retired {
			continue
		}
		fmt.Fprintf(&b, "\t%s = %q // %s\n", c.Name, c.Code, c.Summary)
	}
	b.WriteString(")\n")
	src, err := format.Source(b.Bytes())
	if err != nil {
		return b.Bytes()
	}
	return src
}
