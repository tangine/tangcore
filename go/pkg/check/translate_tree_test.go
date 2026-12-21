//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestTranslationPaths — preserve source paths and reject overlapping or existing destinations
package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestTranslationPaths(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "input")
	nested := filepath.Join(src, "nested")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(nested, "motion.md")
	const original = "## tangdown:주제\n- 이 문서는 `robot` 의 `motion` 이다\n## tangdown:사안\n- `advance` 의 경우에\n  1. `ready` 는 일반 규칙이다\n"
	if err := os.WriteFile(name, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{"", src, nested, filepath.Join(src, "other"), filepath.Join(root, "input", "nested", "out")} {
		if err := translationDestination(src, out); err == nil {
			t.Errorf("accepted %q", out)
		}
	}
	link := filepath.Join(root, "alias")
	if err := os.Symlink(nested, link); err == nil && translationDestination(src, filepath.Join(link, "output")) == nil {
		t.Fatal("accepted symlink into input")
	}
	out := filepath.Join(root, "en")
	ctx := tangine.NewContext()
	in := tangine.InSpec{Name: "path", Value: src}
	dest := tangine.InSpec{Name: "out", Value: out}
	lang := tangine.InSpec{Name: "to", Value: "en"}
	result := tangine.OutSpec{Name: "files", Path: []string{"files"}}
	files := tangine.InSpec{Name: "files", Path: []string{"files"}}
	if err := TranslateTree(ctx, tangine.Backing{in, dest, lang, result}); err != nil {
		t.Fatal(err)
	}
	if err := WriteTranslation(ctx, tangine.Backing{files, dest}); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(out, "nested", "motion.md"))
	if err != nil || !strings.Contains(string(text), "in case of `advance`") {
		t.Fatalf("%s: %v", text, err)
	}
	if err := WriteTranslation(ctx, tangine.Backing{files, dest}); err == nil {
		t.Fatal("overwrote directory")
	}
	in.Value = name
	dest.Value = name
	if err := TranslateFile(ctx, tangine.Backing{in, lang, result}); err != nil {
		t.Fatal(err)
	}
	if err := WriteTranslation(ctx, tangine.Backing{files, dest}); err == nil {
		t.Fatal("overwrote input")
	}
	text, err = os.ReadFile(name)
	if err != nil || string(text) != original {
		t.Fatal("changed original", err)
	}
}
