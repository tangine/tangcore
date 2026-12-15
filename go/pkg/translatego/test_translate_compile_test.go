//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestTranslateCompile — a mixed English/Korean package using its sibling's cases and another TANGO package's case translates to Go that builds and runs
package translatego

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/internal/demomod"
)

// TestTranslateCompile lays out the shopTree packages in a throwaway module
// demo (demomod.Write), translates shop and bank, writes the files where
// Translate places them, adds hand-written host functions and a test to
// shop, and runs `go test ./...`: `can order` holds when the Korean
// sibling's case (amount below 100) or package bank's case (positive
// balance, imported as demo/bank) holds, so PlaceOrder and Gyeolje (which
// judges the English sibling's case) both fire unless neither holds; audit
// and refund, conditioned on bank's case through `bank`.`solvent`, fire when
// the balance is positive.
func TestTranslateCompile(t *testing.T) {
	root := t.TempDir()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(root, "demo", repoRoot); err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, shopTree())
	files, diags, err := Translate([]string{filepath.Join(root, "shop"), filepath.Join(root, "bank")}, Options{})
	if err != nil || len(diags) != 0 {
		t.Fatalf("diags %v, err %v", diags, err)
	}
	for _, f := range files {
		if err := os.WriteFile(f.Path, []byte(f.Source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeTree(t, root, map[string]string{
		"shop/host.go": `package shop

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

var calls []string

func reserve(ctx toulmin.Context, backing toulmin.Backing) error {
	calls = append(calls, "reserve")
	return nil
}

func charge(ctx toulmin.Context, backing toulmin.Backing) error {
	calls = append(calls, "charge")
	return nil
}

func audit(ctx toulmin.Context, backing toulmin.Backing) error {
	calls = append(calls, "audit")
	return nil
}

func refund(ctx toulmin.Context, backing toulmin.Backing) error {
	calls = append(calls, "refund")
	return nil
}
`,
		"shop/shop_test.go": `package shop

import (
	"reflect"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestShop(t *testing.T) {
	for _, tt := range []struct {
		balance, amount int
		want            []string
	}{
		{5, 50, []string{"reserve", "audit", "charge", "refund"}},
		{0, 50, []string{"reserve", "charge"}},
		{5, 500, []string{"reserve", "audit", "charge", "refund"}},
		{0, 500, nil},
	} {
		calls = nil
		ctx := toulmin.NewContext()
		ctx.Set("balance", tt.balance)
		ctx.Set("amount", tt.amount)
		if err := PlaceOrder(ctx, nil); err != nil {
			t.Fatal(err)
		}
		if err := Gyeolje(ctx, nil); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(calls, tt.want) {
			t.Errorf("balance %d amount %d: calls %v, want %v", tt.balance, tt.amount, calls, tt.want)
		}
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
