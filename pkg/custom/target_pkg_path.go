//ff:func feature=custom type=util control=selection
//ff:what target.pkgPath — 폴더(루트 아래 상대 경로)의 패키지 참조 경로: 배치 규칙이면 internal/<경로>, 모듈 안이면 import 경로, 아니면 슬래시 상대 경로(루트는 .)
package custom

import "path"

// pkgPath returns the Path of the package in folder rel below the root:
// internal/<rel> in the specs layout, the import path inside a module,
// else rel itself ("." for the root).
func (t target) pkgPath(rel string) string {
	switch {
	case t.layout:
		return path.Join(internalDir, rel)
	case t.module != "":
		return path.Join(t.module, t.modRel, rel)
	default:
		return path.Join(".", rel)
	}
}
