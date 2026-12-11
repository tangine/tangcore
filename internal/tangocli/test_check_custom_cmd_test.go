//ff:func feature=cli type=command control=sequence
//ff:what TestCheckCustomCmd — tango check custom end to end: sorted String() lines and the count on stdout, exit 1 with a check diagnostic, 0 when clean, "." by default, 1 for a missing or non-folder PATH, 2 for two arguments; a folder named custom is a plain PATH of tango check md
package tangocli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckCustomCmd(t *testing.T) {
	run := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := Execute(args, &out, &errOut)
		return code, out.String(), errOut.String()
	}
	dir := t.TempDir()
	write := func(name, body string) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if os.MkdirAll(filepath.Dir(p), 0o755) != nil || os.WriteFile(p, []byte(body), 0o644) != nil {
			t.Fatalf("write %s", p)
		}
	}
	write("app/go.mod", "module example.com/app\n")
	write("app/z/z.go", "package z\n\nimport \"net/http\"\n\nvar C http.Client\n")
	write("app/a/a.go", "package a\n\nimport \"os/exec\"\n\nvar _ = exec.Command\n")
	write("ok/p/p.go", "package p\n\nfunc Helper() int { return 1 }\n")

	app := filepath.Join(dir, "app")
	code, out, errOut := run("check", "custom", app)
	want := filepath.Join(app, "a", "a.go") + `:3:8: TSV-011 [check]: example.com/app/a imports "os/exec", which does database, network, process or file I/O; ` + "a custom function only computes on the values it receives: read and write the database through a model, call an external API through a yongl import client, and use files, sessions, caches and the like through tangostd functions, all called from TANGO\n" +
		filepath.Join(app, "z", "z.go") + `:3:8: TSV-011 [check]: example.com/app/z imports "net/http", which does database, network, process or file I/O; ` + "a custom function only computes on the values it receives: read and write the database through a model, call an external API through a yongl import client, and use files, sessions, caches and the like through tangostd functions, all called from TANGO\n" +
		"check 2, lint 0\n"
	if code != 1 || out != want || errOut != app+": 2 check diagnostics\n" {
		t.Errorf("app: exit %d, stdout\n%s\nwant\n%s\nstderr %q", code, out, want, errOut)
	}

	if code, out, errOut := run("check", "custom", filepath.Join(dir, "ok")); code != 0 || out != "check 0, lint 0\n" || errOut != "" {
		t.Errorf("ok: exit %d, stdout %q, stderr %q", code, out, errOut)
	}

	t.Chdir(filepath.Join(dir, "ok"))
	if code, out, _ := run("check", "custom"); code != 0 || out != "check 0, lint 0\n" {
		t.Errorf("default .: exit %d, stdout %q", code, out)
	}

	if code, _, _ := run("check", "custom", filepath.Join(dir, "none")); code != 1 {
		t.Errorf("missing: exit %d", code)
	}
	if code, _, errOut := run("check", "custom", filepath.Join(app, "go.mod")); code != 1 || errOut != filepath.Join(app, "go.mod")+": not a folder\n" {
		t.Errorf("file: exit %d, stderr %q", code, errOut)
	}
	assertExecute(t, []string{"check", "custom", "a", "b"}, 2, "accepts at most 1 arg(s), received 2", true)

	// custom is a subcommand only under tango check md: tango check md takes a
	// folder named custom as its path.
	if err := os.Mkdir("custom", 0o755); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := run("check", "md", "custom"); code != 0 || out != "ok\n" {
		t.Errorf("md custom: exit %d, stdout %q", code, out)
	}
}
