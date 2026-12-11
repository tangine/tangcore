//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what pkgBuilder.io — 파일 하나가 I/O를 하지 않는지 본다(TSV-011): yongl import 생성 파일은 건너뛰고, import마다 ioImport, os를 쓰는 이름이 있으면 파일 함수 호출을 찾는다
package custom

// io checks that f does no I/O (TSV-011). A client yongl import generated
// (generatedMarker) calls the network by design and is skipped; _test.go
// files never reach here. Every import is judged (ioImport); the names
// under which f uses package os are then searched for its file functions
// (ioCalls).
func (b *pkgBuilder) io(f goFile) {
	if f.generated() {
		return
	}
	var osNames []string
	for _, s := range f.ast.Imports {
		if name := b.ioImport(f, s); name != "" {
			osNames = append(osNames, name)
		}
	}
	if len(osNames) > 0 {
		b.ioCalls(f, osNames)
	}
}
