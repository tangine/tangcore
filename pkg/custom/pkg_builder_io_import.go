//ff:func feature=custom type=rule control=selection
//ff:what pkgBuilder.ioImport — import 하나: I/O 패키지면 TSV-011, os 점 import도 TSV-011, 그 밖의 os import는 파일에서 os를 부르는 이름을 돌려준다
package custom

import (
	"fmt"
	"go/ast"
	"strconv"
)

// ioImport judges import s of f. An I/O package (isIOImport), under any
// name including the dot, is TSV-011 at its path. A dot import of os is
// TSV-011 too: its file functions would be called unqualified, out of
// ioCalls' sight. Any other import of os returns the name f calls it by
// (its alias, else "os"; none for the blank import), for ioCalls.
func (b *pkgBuilder) ioImport(f goFile, s *ast.ImportSpec) string {
	p, _ := strconv.Unquote(s.Path.Value)
	name := "os"
	if s.Name != nil {
		name = s.Name.Name
	}
	switch {
	case isIOImport(p):
		b.diags = append(b.diags, newDiagnostic(f.pos(s.Path.Pos()), CodeIO, fmt.Sprintf("%s imports %q, which does database, network, process or file I/O; %s", b.pkg.Path, p, ioRoute)))
	case p == "os" && name == ".":
		b.diags = append(b.diags, newDiagnostic(f.pos(s.Path.Pos()), CodeIO, fmt.Sprintf("%s dot-imports \"os\", so its file functions would be called unqualified; import os by name; %s", b.pkg.Path, ioRoute)))
	case p == "os" && name != "_":
		return name
	}
	return ""
}
