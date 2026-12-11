//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.finish — 모든 파일을 채운 뒤 var Funcs를 읽고, 등록 이름을 다 알면 Funcs에 없는 공개 rule·do 함수를 찾는다(TSV-010)
package custom

// finish runs the package rules that need every file: Funcs is read
// into Package.Funcs (TSV-007, TSV-008, TSV-009), then, when every
// registered name is known, the exported rule and do functions missing
// from it are reported (TSV-010).
func (b *pkgBuilder) finish() {
	if b.readFuncs() {
		b.unregistered()
	}
}
