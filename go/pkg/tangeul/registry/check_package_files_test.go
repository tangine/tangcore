//ff:func feature=registry type=test control=sequence
//ff:what TestPackageFiles — compose package members without copying source files
package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPackageFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "quest")
	file := filepath.Join(root, "contract.md")
	if err := os.WriteFile(file, []byte("## tangdown:Subject\n- this document is `Contract` of `quest`\n\n## tangdown:Cases\n- define the case of `Ready`\n"), 0600); err != nil {
		t.Fatal(err)
	}
	docs, ds := checkPackage(dir, PackageOptions{Files: map[string][]string{dir: {file}}})
	if len(ds) != 1 || ds[0].Code != "TGV-009" || len(docs) != 1 || docs[0].Path != file || len(docs[0].AbstractCases) != 1 {
		t.Fatalf("docs=%v diagnostics=%v", docs, ds)
	}
}
