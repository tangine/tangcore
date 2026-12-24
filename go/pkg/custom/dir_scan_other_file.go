//ff:func feature=custom type=parser control=selection
//ff:what dirScan.otherFile — .go도 .md도 아닌 파일: std면 interface.yaml의 DB 계약(TSV-013), specs 배치면 TSP-004, 그 밖에는 보지 않는다
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// otherFile judges file p (base name) that is neither a .go file nor a
// .md note. In the tangstd module an interface.yaml is read for a
// database contract (TSV-013). In the specs layout every such file is
// TSP-004: the internal folder holds Go packages only. Anywhere else
// (go.mod, README, data files of a package tree) it is not looked at.
func (s *dirScan) otherFile(p, name string) {
	if s.t.std && name == interfaceFile {
		s.diags = append(s.diags, dbContract(p)...)
	}
	if s.t.layout {
		s.diags = append(s.diags, newDiagnostic(diagnostic.Pos{File: p}, CodeStrayFile, "file "+name+" in the internal folder is neither a .go file nor a .md note"))
	}
}
