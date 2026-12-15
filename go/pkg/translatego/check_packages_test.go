//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckPackages — one package per directory in order, with the diagnostics of all of them
package translatego

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCheckPackages(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, shopTree())
	shop, missing := filepath.Join(root, "shop"), filepath.Join(root, "missing")
	pkgs, diags := checkPackages([]string{shop, missing})
	if len(pkgs) != 2 || pkgs[0].Dir != shop || len(pkgs[0].Docs) != 2 || pkgs[1].Dir != missing || pkgs[1].Docs != nil {
		t.Fatalf("pkgs = %+v", pkgs)
	}
	if len(diags) != 1 || diags[0].Code != diag.CodePackageLoad || diags[0].Path != missing {
		t.Fatalf("diags = %v", diags)
	}
	if pkgs, diags := checkPackages(nil); len(pkgs) != 0 || diags != nil {
		t.Fatalf("no directories: %v %v", pkgs, diags)
	}
}
