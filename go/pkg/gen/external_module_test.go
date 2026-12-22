//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestExternalModule — import a generated provider from an independent consumer
package gen_test

import (
	"github.com/tangine/tangcore/go/internal/demomod"
	"github.com/tangine/tangcore/go/pkg/codec/en"
	"github.com/tangine/tangcore/go/pkg/codec/ko"
	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangcore/go/pkg/validate"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExternalModule(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	provider, consumer := t.TempDir(), t.TempDir()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	write := func(dir, name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for dir, name := range map[string]string{provider: "example.org/library", consumer: "example.org/client"} {
		mod, e := demomod.GoMod(name, root)
		if e != nil {
			t.Fatal(e)
		}
		if dir == consumer {
			mod += "\nrequire example.org/library v0.0.0\nreplace example.org/library => " + filepath.ToSlash(provider) + "\n"
		}
		write(dir, "go.mod", mod)
	}
	src := "## tangdown:Subject\n- this document is `source` of `library`\n## tangdown:Cases\n- in case of `판정대상`\n  1. `pass` is a general rule\n- in case of `done`\n  1. `end` is a general rule\n## tangdown:Systems\n- System `분석` runs for at most 2 ticks\n  1. judge `판정대상`\n  2. stop if `done`\n## tangdown:Provides\n- provides `준비`\n  1. do `prepare`\n## tangdown:Internal\n- on `hidden`\n  1. do `prepare`\n"
	ec, kc := en.ENCodec{}, ko.KoCodec{}
	d, e := ec.Encode([]byte(src), filepath.Join(provider, "lib.md"))
	if e != nil {
		t.Fatal(e)
	}
	out, e := gen.Generate(d.AST)
	if e != nil {
		t.Fatal(e)
	}
	write(provider, "lib.go", out)
	write(provider, "host.go", `package library
import tm "github.com/tangine/tangine/go/pkg/tangine"
func pass(c tm.Context,_ tm.Backing)(float64,any){return 1,"good"}
func end(c tm.Context,_ tm.Backing)(float64,any){return 1,nil}
func prepare(c tm.Context,_ tm.Backing)error{c.Set("prepared",true);return nil}
`)
	eng := "## tangdown:Subject\n- this document is `use` of `client`\n## tangdown:See\n- see `lib` from `example.org/library`\n## tangdown:Cases\n- in case of `ok`\n  1. `enabled` is a general rule checking `lib`.`판정대상`\n## tangdown:Provides\n- provides `start`\n  1. do `lib`.`준비` when `ok`\n  2. execute system `lib`.`분석`\n"
	kor := "## tangdown:주제\n- 이 문서는 `client` 의 `use` 이다\n## tangdown:참조\n- `lib` 는 `example.org/library` 에서 참조한다\n## tangdown:사안\n- `ok` 의 경우에\n  1. `enabled` 는 `lib`.`판정대상` 판정 쓰는 일반 규칙이다\n## tangdown:업무\n- `start` 를 한다면\n  1. `ok` 이면 `lib`.`준비` 한다\n  2. `lib`.`분석` 시스템을 실행한다\n"
	path := filepath.Join(consumer, "use.md")
	var got string
	for _, text := range []string{eng, kor} {
		parse := ec.Encode
		if text == kor {
			parse = kc.Encode
		}
		d, e := parse([]byte(text), path)
		if e != nil {
			t.Fatal(e)
		}
		if ds := validate.DiagnoseInPackage(d.AST, nil, map[string]map[string]bool{}); ds.Err() != nil {
			t.Fatal(ds.Err())
		}
		code, e := gen.Generate(d.AST)
		if e != nil {
			t.Fatal(e)
		}
		if got != "" && got != code {
			t.Fatal("different locale output")
		}
		got = code
	}
	for _, word := range []string{"판정대상", "준비", "분석"} {
		d, e := ec.Encode([]byte(strings.ReplaceAll(eng, word, "hidden")), path)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = gen.Generate(d.AST); e == nil {
			t.Fatal("accepted hidden", word)
		}
	}
	write(consumer, "use.go", got)
	write(consumer, "use_test.go", `package client
import ("testing";tm "github.com/tangine/tangine/go/pkg/tangine")
func TestCalls(t *testing.T){
 c:=tm.NewContext();if err:=Start(c,nil);err!=nil{t.Fatal(err)}
 if v,_:=c.Get("prepared");v!=true{t.Fatal("provided call",v)}
 raw,_:=c.Get("judgments");if raw.(map[string]any)["done"].(map[string]any)["verdict"]!=float64(1){t.Fatal("stop verdict",raw)}
 if v,_:=CheckingOk(c,nil);v!=1{t.Fatal(v)}
}`)
	cmd := exec.Command("go", "test", "-mod=mod", ".")
	cmd.Dir = consumer
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", out, e)
	}
}
