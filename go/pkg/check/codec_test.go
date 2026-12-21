//ff:func feature=check type=test control=sequence
//ff:what TestCodec — round-trip English Markdown with the same backing paths as the generated CLI
package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCodec(t *testing.T) {
	const src = "## tangdown:Subject\n- this document is `x` of `p`\n\n" +
		"## tangdown:Rules\n- `qualifies` uses `isQualified`\n\n" +
		"## tangdown:Cases\n- in case of `gate`\n  1. `qualifies` is a general rule\n"
	root := t.TempDir()
	path := filepath.Join(root, "doc.md")
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	ctx := tangine.NewContext()
	input := tangine.InSpec{Name: "path", Value: path}
	output := tangine.OutSpec{Name: "document", Path: []string{"doc"}}
	document := tangine.InSpec{Name: "document", Path: []string{"doc"}}
	if err := EncodeSurface(ctx, tangine.Backing{input, output}); err != nil {
		t.Fatal(err)
	}
	if err := SaveDocument(ctx, tangine.Backing{input, document, tangine.InSpec{Name: "out", Value: root}}); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("output directory accepted: %v", err)
	}
	if err := SaveDocument(ctx, tangine.Backing{input, document}); err != nil {
		t.Fatal(err)
	}
	read := tangine.InSpec{Name: "path", Value: filepath.Join(root, "doc.geul")}
	if err := ReadExecutable(ctx, tangine.Backing{read, output}); err != nil {
		t.Fatal(err)
	}
	rendered := tangine.OutSpec{Name: "text", Path: []string{"surface"}}
	if err := RenderDocument(ctx, tangine.Backing{document, rendered}); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out.md")
	if err := WriteSurface(ctx, tangine.Backing{tangine.InSpec{Name: "text", Path: []string{"surface"}}, tangine.InSpec{Name: "out", Value: out}}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(out); err != nil || string(got) != src {
		t.Fatalf("verbatim: %q, %v", got, err)
	}
	if err := RenderDocument(ctx, tangine.Backing{document, rendered, tangine.InSpec{Name: "locale", Value: "en"}}); err != nil {
		t.Fatal(err)
	}
	if err := RenderDocument(ctx, tangine.Backing{document, rendered, tangine.InSpec{Name: "locale", Value: "unknown"}}); err == nil {
		t.Error("unknown locale accepted")
	}
	if err := EncodeSurface(ctx, tangine.Backing{read, output}); err == nil {
		t.Error("encoding executable accepted")
	}
	if err := ReadExecutable(ctx, tangine.Backing{input, output}); err == nil {
		t.Error("executing text accepted")
	}
	if err := os.WriteFile(path, []byte("## tangdown:Subject\n- malformed\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := EncodeSurface(ctx, tangine.Backing{input, output}); err == nil {
		t.Error("malformed subject accepted")
	}
}
