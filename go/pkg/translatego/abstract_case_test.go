//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what TestAbstractCase — declaration, binding, references and code generation in a mixed-language package
package translatego

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/en"
	"github.com/tangine/tangcore/go/pkg/codec/ko"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAbstractCase(t *testing.T) {
	const contract = "## tangdown:주제\n- 이 문서는 `quest` 의 `contract` 이다\n\n## tangdown:사안\n- `Ready` 의 경우를 정하라\n"
	const consumer = "## tangdown:Subject\n- this document is `worker` of `quest`\n\n## tangdown:Cases\n- in case of `Ready`\n  1. `usable` is a general rule\n"
	const framework = "## tangdown:Subject\n- this document is `dispatch` of `quest`\n\n## tangdown:Cases\n- in case of `Start`\n  1. `ok` is a general rule checking `Ready`\n"
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"a.md": contract, "b.md": consumer, "c.md": framework})
	docs, diags := registry.CheckPackage(dir)
	for _, d := range diags {
		if d.Level == diagnostic.LevelCheck {
			t.Fatal(diags)
		}
	}
	if len(docs) != 3 || len(docs[0].AbstractCases) != 1 || len(docs[0].Cases) != 0 {
		t.Fatalf("contract was not parsed separately: %v", diags)
	}
	files, _, err := gen.GeneratePackage(docs, make([]gen.GenerateOptions, 3))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(files[0], "import") || strings.Count(strings.Join(files, ""), "func CheckingReady(") != 1 || !strings.Contains(files[2], "CheckingReady") {
		t.Fatalf("unexpected binding: %s", files)
	}
	if _, err := gen.GenerateWithOptions(docs[0], gen.GenerateOptions{}); err == nil {
		t.Error("generated an unresolved contract")
	}
	d, err := ko.KoCodec{}.Encode([]byte(contract), "a.md")
	if err != nil {
		t.Fatal(err)
	}
	english, err := doc.Render(d, en.ENCodec{})
	if err != nil || !strings.Contains(string(english), "\n- define the case of `Ready`") {
		t.Fatalf("English: %s %v", english, err)
	}
	d, err = en.ENCodec{}.Encode(english, "a.md")
	if err != nil {
		t.Fatal(err)
	}
	korean, err := doc.Render(d, ko.KoCodec{})
	if err != nil || !strings.Contains(string(korean), "\n- `Ready` 의 경우를 정하라") {
		t.Fatalf("Korean: %s %v", korean, err)
	}
	for _, tc := range []struct {
		name, code string
		files      map[string]string
	}{
		{"missing", diag.CodeMissingCase, map[string]string{"a.md": contract}},
		{"duplicate within document", diag.CodeDuplicateName, map[string]string{"a.md": contract + "- `Ready` 의 경우를 정하라\n", "b.md": consumer}},
		{"duplicate definition within document", diag.CodeDuplicateName, map[string]string{"a.md": contract, "b.md": consumer + "- in case of `Ready`\n  1. `other` is a general rule\n"}},
		{"duplicate implementation", diag.CodePackageDuplicate, map[string]string{"a.md": contract, "b.md": consumer, "c.md": strings.Replace(consumer, "worker", "another", 1)}},
		{"duplicate declaration", diag.CodePackageDuplicate, map[string]string{"a.md": contract, "b.md": consumer, "c.md": strings.Replace(string(english), "contract", "another", 1)}},
		{"Korean body", "TGP-", map[string]string{"a.md": contract + "  1. `r` 은 일반 규칙이다\n"}},
		{"English body", "TGP-", map[string]string{"a.md": string(english) + "  1. `r` is a general rule\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, tc.files)
			docs, diags := registry.CheckPackage(dir)
			found := false
			for _, d := range diags {
				found = found || d.Level == diagnostic.LevelCheck && strings.HasPrefix(d.Code, tc.code)
			}
			if !found {
				t.Fatalf("want %s, got %v", tc.code, diags)
			}
			if _, _, err := gen.GeneratePackage(docs, make([]gen.GenerateOptions, len(docs))); err == nil {
				t.Fatal("generated invalid package")
			}
		})
	}
}
