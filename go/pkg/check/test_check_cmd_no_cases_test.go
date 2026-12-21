//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestCheckCmdNoCases — tangdown check md and encode on documents without a Cases/사안 section: a package directory, single EN/KO files, TGP-005 when none of Cases/Provides/Internal, and the .geul outcome
package check

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckCmdNoCases runs "tangdown check md" and "tangdown encode" through Execute
// on documents without a Cases (사안) section. A tree whose ops package holds
// an English endpoint-only document and a Korean 내부-only document, both
// conditioned on a sibling's case that checks package policy in .., checks
// "ok". A single case-less English or Korean file with unconditional do
// statements checks "ok". A document with only a Subject (주제) fails with
// TGP-005 in either language. Encoding a case-less document with only
// required inputs writes a .geul that checks "ok"; one with a provides do is
// rejected with the stream's explicit error.
func TestCheckCmdNoCases(t *testing.T) {
	run := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := runCLI(t, args, &out, &errOut)
		return code, out.String(), errOut.String()
	}
	root := t.TempDir()
	writeCheckFile(t, filepath.Join(root, "policy", "policy.md"), "## tangdown:Subject\n- this document is `policy` of `policy`\n\n## tangdown:Cases\n- in case of `approved`\n  1. `funded` is a general rule\n")
	writeCheckFile(t, filepath.Join(root, "ops", "gate.md"), "## tangdown:Subject\n- this document is `gate` of `ops`\n\n## tangdown:See\n- see `policy` from `../policy`\n\n## tangdown:Cases\n- in case of `can ship`\n  1. `ok` is a general rule checking `policy`.`approved`\n")
	writeCheckFile(t, filepath.Join(root, "ops", "ship.md"), "## tangdown:Subject\n- this document is `ship` of `ops`\n\n## tangdown:Provides\n- provides `ship order`\n  1. do `reserve` when `can ship`\n  2. do `reject` unless `can ship`\n")
	writeCheckFile(t, filepath.Join(root, "ops", "tick.md"), "## tangdown:주제\n- 이 문서는 `ops` 의 `tick` 이다\n\n## tangdown:내부\n- `start` 발생 시\n  1. `can ship` 면 한 번만 `reserve` 한다\n")
	if code, out, errOut := run("check", "md", root); code != 0 || out != "ok\n" || errOut != "" {
		t.Errorf("tree: exit %d, stdout %q, stderr %q", code, out, errOut)
	}

	dir := t.TempDir()
	en := filepath.Join(dir, "en.md")
	writeCheckFile(t, en, "## tangdown:Subject\n- this document is `en` of `solo`\n\n## tangdown:Provides\n- provides `hello`\n  1. `name` is required\n  2. do `greet`\n")
	ko := filepath.Join(dir, "ko.md")
	writeCheckFile(t, ko, "## tangdown:주제\n- 이 문서는 `solo` 의 `ko` 이다\n\n## tangdown:내부\n- `start` 발생 시\n  1. 한 번만 `greet` 한다\n")
	for _, p := range []string{en, ko} {
		if code, out, errOut := run("check", "md", p); code != 0 || out != "ok\n" || errOut != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", p, code, out, errOut)
		}
	}

	bareEN := filepath.Join(dir, "bare-en.md")
	writeCheckFile(t, bareEN, "## tangdown:Subject\n- this document is `bare` of `solo`\n")
	bareKO := filepath.Join(dir, "bare-ko.md")
	writeCheckFile(t, bareKO, "## tangdown:주제\n- 이 문서는 `solo` 의 `bare` 이다\n")
	for p, want := range map[string]string{
		bareEN: bareEN + ":1:1: TGP-005 error: at least one of tangdown:Cases, tangdown:Provides, tangdown:Internal sections is required\n",
		bareKO: bareKO + ":1:1: TGP-005 error: at least one of tangdown:사안, tangdown:업무, tangdown:내부 sections is required\n",
	} {
		if code, out, errOut := run("check", "md", p); code != 1 || out != "" || errOut != want {
			t.Errorf("%s: exit %d, stdout %q, stderr %q, want %q", p, code, out, errOut, want)
		}
	}

	req := filepath.Join(dir, "req.md")
	writeCheckFile(t, req, "## tangdown:Subject\n- this document is `req` of `solo`\n\n## tangdown:Provides\n- provides `submit`\n  1. `id` is required\n")
	geul := filepath.Join(dir, "req.geul")
	if code, _, errOut := run("encode", req, "-o", geul); code != 0 {
		t.Fatalf("encode req: exit %d, stderr %q", code, errOut)
	}
	if code, out, errOut := run("check", "md", geul); code != 0 || out != "ok\n" || errOut != "" {
		t.Errorf("req.geul: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	code, _, errOut := run("encode", en, "-o", filepath.Join(dir, "en.geul"))
	if want := `provides "hello": a do statement cannot be encoded`; code == 0 || !strings.Contains(errOut, want) {
		t.Errorf("encode en: exit %d, stderr %q, want %q", code, errOut, want)
	}
}
