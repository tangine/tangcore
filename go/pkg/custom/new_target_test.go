//ff:func feature=custom type=test control=iteration dimension=1
//ff:what newTarget — 가장 가까운 go.mod의 module로 std를 가리고(tangostd와 그 아래만), specs 폴더는 배치 규칙, 모듈 안 루트의 상대 경로를 채운다
package custom

import (
	"path/filepath"
	"testing"
)

func TestNewTarget(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"core/go.mod":             "module github.com/toulminhq/tangocore/go\n",
		"core/pkg/check/check.go": "package check\n",
		"core/pkg/other/other.go": "package other\n",
		"std/go.mod":              "module github.com/toulminhq/tangostd/go // std\n",
		"std/cache/c.go":          "package cache\n",
		"sub/go.mod":              "module \"github.com/toulminhq/tangostd/go/x\"\n",
		"near/go.mod":             "module github.com/toulminhq/tangostdx\n",
		"specs/manifest.yaml":     "",
		"specs/internal/":         "",
		"bare/manifest.yaml":      "",
	})
	cases := []struct {
		path string
		want target
		ok   bool
	}{
		{"core/pkg/check", target{std: true, module: "github.com/toulminhq/tangocore/go", modRel: "pkg/check"}, true},
		{"core/pkg/other", target{module: "github.com/toulminhq/tangocore/go", modRel: "pkg/other"}, true},
		{"std", target{std: true, module: "github.com/toulminhq/tangostd/go"}, true},
		{"std/cache", target{std: true, module: "github.com/toulminhq/tangostd/go", modRel: "cache"}, true},
		{"sub", target{std: true, module: "github.com/toulminhq/tangostd/go/x"}, true},
		{"near", target{module: "github.com/toulminhq/tangostdx"}, true},
		{"specs", target{layout: true}, true},
		{"bare", target{}, false},
	}
	for _, c := range cases {
		_, got, ok := newTarget(filepath.Join(dir, c.path))
		if ok != c.ok || ok && got != c.want {
			t.Errorf("%s: %+v %v, want %+v %v", c.path, got, ok, c.want, c.ok)
		}
	}
	if (target{module: "m", modRel: "a"}).pkgPath("b") != "m/a/b" || (target{}).pkgPath("") != "." || (target{layout: true}).pkgPath("p") != "internal/p" {
		t.Error("pkgPath")
	}
}
