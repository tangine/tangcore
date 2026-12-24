//ff:type feature=custom type=model
//ff:what pkgBuilder — 패키지 하나를 파일마다 채우며 검사하는 상태(모델, 패키지 수준 이름의 첫 위치, 패키지 함수, var Funcs, 진단)
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// pkgBuilder fills one Package file by file and collects its rule
// findings. names holds the first position of every package-level name
// seen so far (for TSV-006). fns holds the first declaration of every
// package function (no methods) by name, and fnList the same in file then
// source order. funcs is the first package-level Funcs variable, read by
// finish once every file is in.
type pkgBuilder struct {
	std    bool // tangstd: no TSV-011
	pkg    Package
	names  map[string]diagnostic.Pos
	fns    map[string]topFunc
	fnList []topFunc
	funcs  *funcsVar
	diags  []diagnostic.Diagnostic
}
