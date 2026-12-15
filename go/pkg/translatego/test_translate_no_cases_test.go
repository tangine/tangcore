//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestTranslateNoCases — case-less documents conditioned on a sibling's case that checks a TANGO package in .. pass the package check and build and run
package translatego

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/internal/demomod"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
)

// TestTranslateNoCases lays out noCasesTree in a throwaway module demo: the
// package check (registry.DiagnosePackage) reports nothing for ops, Translate
// generates ops, policy and solo, the case-less documents' files hold no Checking
// function and no graph, and `go test ./...` builds them with hand-written
// host functions and runs ShipOrder: reserve fires when policy's `approved`
// holds (positive balance), reject otherwise; solo, a package without any
// case, builds with its host function and runs Hello.
func TestTranslateNoCases(t *testing.T) {
	root := t.TempDir()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(root, "demo", repoRoot); err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, noCasesTree())
	if diags := registry.DiagnosePackage(filepath.Join(root, "ops")); len(diags) != 0 {
		t.Fatalf("package check of ops: %v", diags)
	}
	files, diags, err := Translate([]string{filepath.Join(root, "ops"), filepath.Join(root, "policy"), filepath.Join(root, "solo")}, Options{})
	if err != nil || len(diags) != 0 {
		t.Fatalf("diags %v, err %v", diags, err)
	}
	for _, f := range files {
		base := filepath.Base(f.Path)
		if (base == "ship.go" || base == "tick.go" || base == "ping.go" || base == "solo.go") && (strings.Contains(f.Source, "func Checking") || strings.Contains(f.Source, "toulmin.NewGraph")) {
			t.Errorf("%s: a case-less document generated a Checking function or a graph:\n%s", base, f.Source)
		}
		if err := os.WriteFile(f.Path, []byte(f.Source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeTree(t, root, map[string]string{
		"ops/host.go": `package ops

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

var calls []string

func reserve(ctx toulmin.Context, backing toulmin.Backing) error {
	calls = append(calls, "reserve")
	return nil
}

func reject(ctx toulmin.Context, backing toulmin.Backing) error {
	calls = append(calls, "reject")
	return nil
}
`,
		"ops/ops_test.go": `package ops

import (
	"reflect"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestShip(t *testing.T) {
	for _, tt := range []struct {
		balance int
		want    []string
	}{
		{5, []string{"reserve"}},
		{0, []string{"reject"}},
	} {
		calls = nil
		ctx := toulmin.NewContext()
		ctx.Set("balance", tt.balance)
		if err := ShipOrder(ctx, nil); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(calls, tt.want) {
			t.Errorf("balance %d: calls %v, want %v", tt.balance, calls, tt.want)
		}
	}
	calls = nil
	if err := Ping(toulmin.NewContext(), nil); err != nil || !reflect.DeepEqual(calls, []string{"reject"}) {
		t.Errorf("Ping: err %v, calls %v", err, calls)
	}
}
`,
		"solo/host.go": `package solo

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

var greeted int

func greet(ctx toulmin.Context, backing toulmin.Backing) error {
	greeted++
	return nil
}
`,
		"solo/solo_test.go": `package solo

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestHello(t *testing.T) {
	ctx := toulmin.NewContext()
	if err := Hello(ctx, nil); err == nil {
		t.Fatal("Hello without name: want the required-input error")
	}
	ctx.Set("name", "x")
	if err := Hello(ctx, nil); err != nil || greeted != 1 {
		t.Fatalf("Hello: err %v, greeted %d", err, greeted)
	}
}
`,
	})
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir, cmd.Env = root, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		for _, f := range files {
			t.Logf("--- %s ---\n%s", f.Path, f.Source)
		}
		t.Fatalf("generated packages failed: %v\n%s", err, out)
	}
}
