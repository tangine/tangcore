//ff:func feature=custom type=test control=sequence
//ff:what ParseDir — backing 폴더(manifest.yaml)와 internal 폴더를 받아 패키지를 경로 순으로 읽고 배치·패키지·Funcs 위반을 위치 순으로 진단하며, internal 없는 specs는 빈 결과, 두 번 돌려도 같다
package custom

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseDir(t *testing.T) {
	const tm = "import \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n"
	backing := writeTree(t, map[string]string{
		"manifest.yaml":                "backend: {}\n",
		"internal/pay/charge.go":       "package pay\n\n" + tm + "var Funcs = toulmin.Registry{\"Charge\": {Fn: Charge}}\n\nfunc Charge(ctx toulmin.Context, s toulmin.Backing) error { ctx.Set(\"k\", 1); return nil }\n",
		"internal/pay/charge_test.go":  "package pay\n\nfunc TestX() {}\n",
		"internal/pay/README.md":       "# pay\n",
		"internal/pay/testdata/x.json": "{}\n",
		"internal/pay/.hidden.go":      "package nope\n",
		"internal/pay/bad.go":          "package pay\n\nimport 5\n",
		"internal/notify/mail/send.go": "package mail\n\n" + tm + "func Send(c toulmin.Context, s toulmin.Backing) error { c.Set(\"k\", 1); return nil }\n",
		"internal/root.go":             "package root\n",
		"internal/notes.md":            "# notes\n",
		"internal/pay/rates.json":      "{}\n",
		"internal/_draft/x.go":         "package draft\n",
		"internal/my pay/x.go":         "package x\n",
		"internal/empty/":              "",
	})

	pkgs, diags := ParseDir(backing)
	if len(pkgs) != 2 || pkgs[0].Path != "internal/notify/mail" || pkgs[1].Path != "internal/pay" ||
		pkgs[1].Name != "pay" || len(pkgs[1].Files) != 1 || pkgs[1].Funcs[0].Kind != KindDo {
		t.Fatalf("packages = %+v", pkgs)
	}
	want := []string{
		"internal/_draft:0:0 " + CodeGoIgnored,
		"internal/empty:0:0 " + CodeEmptyPackage,
		"internal/my pay:0:0 " + CodeFolderName,
		"internal/notify/mail/send.go:5:6 " + CodeUnregistered,
		"internal/pay/bad.go:3:8 " + CodeSyntax,
		"internal/pay/rates.json:0:0 " + CodeStrayFile,
		"internal/root.go:0:0 " + CodeRootFile,
	}
	if got := diagCodes(backing, diags); !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}

	// The internal folder itself gives the same packages.
	again, _ := ParseDir(filepath.Join(backing, "internal"))
	a, _ := json.Marshal(pkgs)
	b, _ := json.Marshal(again)
	if string(a) != string(b) {
		t.Errorf("internal folder differs from specs folder")
	}

	// A specs folder without internal/ has no user code; a missing
	// internal folder given directly is TSP-001.
	bare := writeTree(t, map[string]string{"manifest.yaml": ""})
	if p, d := ParseDir(bare); p != nil || d != nil {
		t.Errorf("bare backing: %v %v", p, d)
	}
	if _, d := ParseDir(filepath.Join(bare, "internal")); len(d) != 1 || d[0].Code != CodeRead {
		t.Errorf("missing internal: %v", d)
	}
}
