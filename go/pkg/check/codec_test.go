//ff:func feature=check type=test control=sequence
//ff:what TestCodec — round-trip English Markdown with the same backing paths as the generated CLI
package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestCodec(t *testing.T) {
	const src = "## tango:Subject\n- this document is `x` of `p`\n\n" +
		"## tango:Rules\n- `qualifies` uses `isQualified`\n\n" +
		"## tango:Cases\n- in case of `gate`\n  1. `qualifies` is a general rule\n"
	root := t.TempDir()
	path := filepath.Join(root, "doc.md")
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	ctx := toulmin.NewContext()
	input := toulmin.InSpec{Name: "path", Value: path}
	output := toulmin.OutSpec{Name: "document", Path: []string{"doc"}}
	document := toulmin.InSpec{Name: "document", Path: []string{"doc"}}
	if err := EncodeSurface(ctx, toulmin.Backing{input, output}); err != nil {
		t.Fatal(err)
	}
	if err := SaveDocument(ctx, toulmin.Backing{input, document, toulmin.InSpec{Name: "out", Value: root}}); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("output directory accepted: %v", err)
	}
	if err := SaveDocument(ctx, toulmin.Backing{input, document}); err != nil {
		t.Fatal(err)
	}
	read := toulmin.InSpec{Name: "path", Value: filepath.Join(root, "doc.geul")}
	if err := ReadExecutable(ctx, toulmin.Backing{read, output}); err != nil {
		t.Fatal(err)
	}
	rendered := toulmin.OutSpec{Name: "text", Path: []string{"surface"}}
	if err := RenderDocument(ctx, toulmin.Backing{document, rendered}); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out.md")
	if err := WriteSurface(ctx, toulmin.Backing{toulmin.InSpec{Name: "text", Path: []string{"surface"}}, toulmin.InSpec{Name: "out", Value: out}}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(out); err != nil || string(got) != src {
		t.Fatalf("verbatim: %q, %v", got, err)
	}
	if err := RenderDocument(ctx, toulmin.Backing{document, rendered, toulmin.InSpec{Name: "locale", Value: "en"}}); err != nil {
		t.Fatal(err)
	}
	if err := RenderDocument(ctx, toulmin.Backing{document, rendered, toulmin.InSpec{Name: "locale", Value: "unknown"}}); err == nil {
		t.Error("unknown locale accepted")
	}
	if err := EncodeSurface(ctx, toulmin.Backing{read, output}); err == nil {
		t.Error("encoding executable accepted")
	}
	if err := ReadExecutable(ctx, toulmin.Backing{input, output}); err == nil {
		t.Error("executing text accepted")
	}
	if err := os.WriteFile(path, []byte("## tango:Subject\n- malformed\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := EncodeSurface(ctx, toulmin.Backing{input, output}); err == nil {
		t.Error("malformed subject accepted")
	}
}
