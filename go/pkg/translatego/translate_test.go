//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestTranslate — Translate stops at a parse error, a package rule violation, an unresolvable reference, a Funcs finding or an unreadable Go package (TGV-040), and otherwise returns the files with the warnings
package translatego

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTranslate(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, shopTree())
	writeTree(t, root, funcsTree())
	writeTree(t, root, map[string]string{
		"parseerr/x.md": "## tangdown:Subject\n- this document is `x` of `parseerr`\n",
		"mismatch/a.md": "## tangdown:Subject\n- this document is `a` of `mismatch`\n\n## tangdown:Cases\n- in case of `x`\n  1. `r` is a general rule\n",
		"mismatch/b.md": "## tangdown:Subject\n- this document is `b` of `other`\n\n## tangdown:Cases\n- in case of `y`\n  1. `r` is a general rule\n",
		"badref/a.md": "## tangdown:Subject\n- this document is `a` of `badref`\n\n## tangdown:See\n- see `bank` from `../bank`\n\n" +
			"## tangdown:Cases\n- in case of `x`\n  1. `r` is a general rule checking `bank`.`missing`\n",
		"warn/w.md":        "## tangdown:Subject\n- this document is `w` of `warned`\n\n## tangdown:Cases\n- in case of `x`\n  1. `r` is a general rule\n",
		"nodocs/README.md": "# not a TANGDOWN document\n",
		"load/l.md": "## tangdown:Subject\n- this document is `l` of `load`\n\n## tangdown:See\n- see `m` from `fx/missing`\n\n" +
			"## tangdown:Rules\n- `ok` uses `m`.`X`\n\n## tangdown:Cases\n- in case of `n`\n  1. `ok` is a general rule\n",
	})
	writeFuncsStubs(t, root, expressionStub, ".")
	dir := func(name string) string { return filepath.Join(root, name) }
	for _, tt := range []struct {
		name string
		dirs []string
		code string
		line int
	}{
		{"parse error", []string{dir("shop"), dir("parseerr")}, diag.CodeRequiredSection, 1},
		{"package rule", []string{dir("mismatch")}, diag.CodePackageMismatch, 2},
		{"unresolvable reference", []string{dir("badref")}, diag.CodeMissingCase, 9},
	} {
		files, diags, err := Translate(tt.dirs, Options{})
		var errs diag.List
		if files != nil || !errors.As(err, &errs) || len(errs) == 0 || errs[0].Code != tt.code || errs[0].Pos.Line != tt.line {
			t.Errorf("%s: files %v, diags %v, err %v", tt.name, files, diags, err)
		}
	}
	files, diags, err := Translate([]string{dir("pol")}, Options{})
	if files != nil || len(diags) != 0 || err == nil || !strings.Contains(err.Error(), "has no Funcs") {
		t.Errorf("funcs: files %v, diags %v, err %v", files, diags, err)
	}
	files, _, err = Translate([]string{dir("load")}, Options{})
	var loadErrs diag.List
	if files != nil || !errors.As(err, &loadErrs) || len(loadErrs) != 1 || loadErrs[0].Code != diag.CodeFuncsLoad || loadErrs[0].Pos.Line != 5 {
		t.Errorf("funcs load: files %v, err %v", files, err)
	}
	files, diags, err = Translate([]string{dir("shop"), dir("bank"), dir("nodocs"), dir("warn")}, Options{})
	if err != nil || len(files) != 7 {
		t.Fatalf("files %v, diags %v, err %v", files, diags, err)
	}
	if len(diags) != 1 || diags[0].Code != diag.CodePackageDirName || diags[0].Level != diagnostic.LevelLint {
		t.Errorf("diags = %v, want the one TGL-005 warning", diags)
	}
	if files[len(files)-1].Path != filepath.Join(dir("warn"), "tangdown_helpers.go") {
		t.Errorf("last file = %q", files[len(files)-1].Path)
	}
}
