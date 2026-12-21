//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what pkgBuilder.valueSpec — var·const spec의 이름마다 올리고, 처음 보는 Funcs면 그 초기값과 함께 둔다
package custom

import "go/ast"

// valueSpec declares every name of a var or const spec. The first
// package-level name Funcs is kept with its own initializer (nil when the
// spec has none for it, as in var Funcs tangine.Registry or
// var a, Funcs = f()); finish reads it.
func (b *pkgBuilder) valueSpec(f goFile, s *ast.ValueSpec) {
	for i, id := range s.Names {
		b.declare(f, id)
		if id.Name != "Funcs" || b.funcs != nil {
			continue
		}
		b.funcs = &funcsVar{file: f, name: id}
		if len(s.Values) == len(s.Names) {
			b.funcs.value = s.Values[i]
		}
	}
}
