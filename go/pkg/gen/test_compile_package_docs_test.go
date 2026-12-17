//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestCompilePackageDocs — an English and a Korean document of one TANGO package pass the package check, generate as one Go package sharing one helper file, and build and run calling each other's cases
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/internal/demomod"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/parser"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
)

// TestCompilePackageDocs writes two documents of package shop into one
// directory — order.md in English, payment.md in Korean — each with a host
// rule calling tangostd's expression package, a host rule
// with `{…}` arguments holding nested ctx references, an endpoint and an
// `on start` handler (the same event in both). The English case checks the
// Korean case (a node `checking`) and the Korean endpoint and handler are
// conditioned on the English case; the English endpoint and its `every …
// until` runner judge the Korean case. registry.DiagnosePackage reports
// nothing for the directory; GeneratePackage gives one file per document and
// one helper file, which `go test` builds and runs in a throwaway module with
// hand-written same-package host functions: both endpoints fire their do
// statements with the nested ctx references resolved, and both on handlers
// and the every runner exist under distinct names.
func TestCompilePackageDocs(t *testing.T) {
	order := "# order\n\n" +
		"## tango:Subject\n- this document is `order` of `shop`\n\n" +
		"## tango:See\n- see `expression` from `tangostd/expression`\n\n" +
		"## tango:Rules\n" +
		"- `stock ok` uses `hasStock` with {sku: ctx[\"req\"][\"sku\"], opts: {min: 1, who: ctx[\"user\"]}}\n" +
		"- `big order` uses `expression`.`IsGreaterThan` with {value: ctx[\"qty\"], target: 10}\n\n" +
		"## tango:Cases\n" +
		"- in case of `can order`\n" +
		"  1. `stock ok` is a general rule\n" +
		"  2. `big order` is a counter rule\n" +
		"  3. `paid` is an except rule checking `결제 가능`\n" +
		"  4. don't `stock ok` when `big order`\n  5. don't `big order` when `paid`\n\n" +
		"## tango:Provides\n" +
		"- provides `place order`\n" +
		"  1. do `reserve` with {item: {sku: ctx[\"req\"][\"sku\"]}, tags: [ctx[\"user\"], \"web\"]} when `can order`\n" +
		"  2. do `notify` unless `결제 가능`\n\n" +
		"## tango:Internal\n" +
		"- on start\n" +
		"  1. do `notify` once when `can order`\n" +
		"- every 1s until `결제 가능`\n" +
		"  1. do `notify` once when `can order`\n"
	payment := "# 결제\n\n" +
		"## tango:주제\n- 이 문서는 `shop` 의 `payment` 이다\n\n" +
		"## tango:참조\n- `expression` 은 `tangostd/expression` 에서 참조한다\n\n" +
		"## tango:규칙\n" +
		"- `카드 유효` 는 {card: 맥락[\"req\"][\"card\"], meta: {who: 맥락[\"user\"]}, list: [맥락[\"user\"]]} 을 기준으로 하는 `cardValid` 쓰는 규칙이다\n" +
		"- `고액` 은 {value: 맥락[\"amount\"], target: 100} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다\n\n" +
		"## tango:사안\n" +
		"- `결제 가능` 의 경우에\n" +
		"  1. `카드 유효` 는 일반 규칙이다\n" +
		"  2. `고액` 은 예외 규칙이다\n  3. `고액` 이면 `카드 유효` 무효다\n\n" +
		"## tango:업무\n" +
		"- `결제` 를 한다면\n" +
		"  1. `can order` 면 {amount: 맥락[\"req\"][\"amount\"], meta: {who: 맥락[\"user\"]}} 로 `charge` 한다\n" +
		"  2. `결제 가능` 이면 `notify` 한다\n\n" +
		"## tango:내부\n" +
		"- `start` 발생 시\n" +
		"  1. `can order` 면 한 번만 `notify` 한다\n"
	pkgRoot := t.TempDir()
	writeFuncsStubs(t, pkgRoot, map[string][]string{"github.com/toulminhq/tangostd/go/expression": {"IsGreaterThan", "IsGreaterThan"}})
	pkgDir := filepath.Join(pkgRoot, "shop")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	orderPath, paymentPath := filepath.Join(pkgDir, "order.md"), filepath.Join(pkgDir, "payment.md")
	for p, src := range map[string]string{orderPath: order, paymentPath: payment} {
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if diags := registry.DiagnosePackage(pkgDir); len(diags) > 0 {
		t.Fatalf("package check: %v", diags)
	}
	en, err := parser.ParseSource(order, orderPath)
	if err != nil {
		t.Fatal(err)
	}
	kd, err := ko.KoCodec{}.Encode([]byte(payment), paymentPath)
	if err != nil {
		t.Fatal(err)
	}
	files, helpers, err := GeneratePackage([]*ast.Document{en, kd.AST}, []GenerateOptions{{}, {}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(dir, "shop", repoRoot); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{
		"order.go":         files[0],
		"payment.go":       files[1],
		"tango_helpers.go": helpers,
		"host.go": `package shop

import (
	"fmt"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

var calls []string

func hasStock(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {
	sku, _ := toulmin.Arg[string](ctx, backing, "sku")
	opts, _ := toulmin.Arg[map[string]any](ctx, backing, "opts")
	if sku == "A1" && opts["who"] == "kim" && opts["min"] == int64(1) {
		return 1, nil
	}
	return -1, nil
}

func cardValid(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {
	card, _ := toulmin.Arg[string](ctx, backing, "card")
	meta, _ := toulmin.Arg[map[string]any](ctx, backing, "meta")
	list, _ := toulmin.Arg[[]any](ctx, backing, "list")
	if card == "visa" && meta["who"] == "kim" && list[0] == "kim" {
		return 1, nil
	}
	return -1, nil
}

func reserve(ctx toulmin.Context, backing toulmin.Backing) error {
	item, _ := toulmin.Arg[map[string]any](ctx, backing, "item")
	tags, _ := toulmin.Arg[[]any](ctx, backing, "tags")
	calls = append(calls, fmt.Sprint("reserve ", item["sku"], " ", tags))
	return nil
}

func charge(ctx toulmin.Context, backing toulmin.Backing) error {
	amount, _ := toulmin.Arg[int](ctx, backing, "amount")
	meta, _ := toulmin.Arg[map[string]any](ctx, backing, "meta")
	calls = append(calls, fmt.Sprint("charge ", amount, " ", meta["who"]))
	return nil
}

func notify(ctx toulmin.Context, backing toulmin.Backing) error {
	calls = append(calls, "notify")
	return nil
}
`,
		"shop_test.go": `package shop

import (
	"reflect"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestShop(t *testing.T) {
	ctx := toulmin.NewContext()
	ctx.Set("req", map[string]any{"sku": "A1", "card": "visa", "amount": 50})
	ctx.Set("user", "kim")
	ctx.Set("qty", 2)
	ctx.Set("amount", 50)
	if err := PlaceOrder(ctx, nil); err != nil || !reflect.DeepEqual(calls, []string{"reserve A1 [kim web]"}) {
		t.Fatalf("PlaceOrder: %v %v", err, calls)
	}
	calls = nil
	if err := Gyeolje(ctx, nil); err != nil || !reflect.DeepEqual(calls, []string{"charge 50 kim", "notify"}) {
		t.Fatalf("Gyeolje: %v %v", err, calls)
	}
	calls = nil
	if err := onOrderStart0(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := onPaymentStart0(ctx, nil); err != nil || !reflect.DeepEqual(calls, []string{"notify", "notify"}) {
		t.Fatalf("on start: %v %v", err, calls)
	}
	_ = tickOrderCanOrder1
}
`,
	}
	for name, body := range out {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if cmdOut, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated package failed: %v\n%s\n--- order.go ---\n%s\n--- payment.go ---\n%s\n--- helpers ---\n%s", err, cmdOut, files[0], files[1], helpers)
	}
}
