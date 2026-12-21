//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestSystem — parse both locales, render the declaration and run the generated case
package gen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/internal/demomod"
	"github.com/tangine/tangcore/go/pkg/codec/en"
	"github.com/tangine/tangcore/go/pkg/codec/ko"
	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangcore/go/pkg/tangeul/stream"
	"github.com/tangine/tangcore/go/pkg/validate"
)

func TestSystem(t *testing.T) {
	english := "## tangdown:Subject\n- this document is `motion` of `robot`\n## tangdown:Cases\n- in case of `advance`\n  - Alpha is ctx[\"alpha\"].\n  1. `move` is a general rule\n- in case of `done`\n  1. `finished` is a general rule\n- in case of `cancel`\n  1. `cancelled` is a general rule\n## tangdown:Systems\n- System `MNIST` runs for at most 3 ticks\n  1. judge `advance`\n  2. stop if `done`\n  3. stop if `cancel`\n## tangdown:Provides\n- provides `start`\n  1. execute system `MNIST`\n"
	korean := "## tangdown:주제\n- 이 문서는 `robot` 의 `motion` 이다\n## tangdown:사안\n- `advance` 의 경우에\n  - 알파는 맥락[\"alpha\"] 이다.\n  1. `move` 는 일반 규칙이다\n- `done` 의 경우에\n  1. `finished` 는 일반 규칙이다\n- `cancel` 의 경우에\n  1. `cancelled` 는 일반 규칙이다\n## tangdown:시스템\n- `MNIST` 시스템은 최대 3틱 동안\n  1. `advance` 판정한다\n  2. `done` 이면 종료한다\n  3. `cancel` 이면 종료한다\n## tangdown:업무\n- `start` 를 한다면\n  1. `MNIST` 시스템을 실행한다\n"
	kc, ec := ko.KoCodec{}, en.ENCodec{}
	for _, pair := range [][2]string{{"3틱", "0틱"}, {"  2. `done` 이면 종료한다\n  3. `cancel` 이면 종료한다", ""}, {"`done` 이면", "`advance` 이면"}, {"`advance` 판정한다", "`move` 한다"}, {"`done` 이면", "`missing` 이면"}, {"`MNIST` 시스템을", "`other` 시스템을"}} {
		bad := strings.Replace(korean, pair[0], pair[1], 1)
		if d, e := kc.Encode([]byte(bad), "motion.md"); e == nil && validate.Validate(d.AST) == nil {
			t.Fatal("accepted", bad)
		}
	}
	var src string
	for _, kr := range []bool{true, false} {
		parse, input := ec.Encode, english
		if kr {
			parse, input = kc.Encode, korean
		}
		d, err := parse([]byte(input), "motion.md")
		if err != nil {
			t.Fatal(err)
		}
		if err = validate.Validate(d.AST); err != nil {
			t.Fatal(err)
		}
		if _, err = stream.WriteDoc(d); err == nil {
			t.Fatal("lost system")
		}
		code, err := gen.Generate(d.AST)
		if err != nil {
			t.Fatal(err)
		}
		if src != "" && src != code {
			t.Fatal("locale mismatch")
		}
		src = code
	}
	dir := t.TempDir()
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if err = demomod.Write(dir, "robot", repo); err != nil {
		t.Fatal(err)
	}
	host := `package robot
import ("testing";tm "github.com/tangine/tangine/go/pkg/tangine")
func value(c tm.Context,name string)float64{v,_:=c.Get("judgments");return v.(map[string]any)[name].(map[string]any)["verdict"].(float64)}
func move(c tm.Context,_ tm.Backing)(float64,any){return value(c,"advance")+.25,nil}
func cancelled(c tm.Context,_ tm.Backing)(float64,any){v,_:=c.Get("threshold");if v.(float64)==.9{return 1,nil};return 0,nil}
func finished(c tm.Context,_ tm.Backing)(float64,any){v,_:=c.Get("threshold");return value(c,"advance")-v.(float64),nil}
func TestTick(t *testing.T){
 for threshold,want:=range map[float64]float64{.25:.5,1:.75,.9:.25}{
 c:=tm.NewContext();c.Set("alpha",1.5);c.Set("threshold",threshold)
 if e:=Start(c,nil);e!=nil{t.Fatal(e)}
 if got:=value(c,"advance");got!=want{t.Fatalf("%v != %v",got,want)}
 }
}`
	for name, body := range map[string]string{"motion.go": src, "host_test.go": host} {
		if err = os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "-timeout", "10s", ".")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
}

func TestSystemPhases(t *testing.T) {
	eng := "## tangdown:Subject\n- this document is `motion` of `robot`\n## tangdown:Cases\n- in case of `advance`\n  1. `ready` is a general rule\n- in case of `done`\n  1. `finished` is a general rule\n## tangdown:Systems\n- System `drive` runs for at most 4 ticks\n  - Observe\n    1. do `sense`\n    2. do `again` when `advance`\n  - Judge\n    1. judge `advance`\n  - Act\n    1. do `send` when `advance`\n    2. do `halt` unless `advance`\n  - Stop\n    1. stop if `done`\n## tangdown:Provides\n- provides `start`\n  1. execute system `drive`\n"
	kr := "## tangdown:주제\n- 이 문서는 `robot` 의 `motion` 이다\n## tangdown:사안\n- `advance` 의 경우에\n  1. `ready` 는 일반 규칙이다\n- `done` 의 경우에\n  1. `finished` 는 일반 규칙이다\n## tangdown:시스템\n- `drive` 시스템은 최대 4틱 동안\n  - 관측\n    1. `sense` 한다\n    2. `advance` 이면 `again` 한다\n  - 판정\n    1. `advance` 판정한다\n  - 행동\n    1. `advance` 이면 `send` 한다\n    2. `advance` 이 아니면 `halt` 한다\n  - 종료판정\n    1. `done` 이면 종료한다\n## tangdown:업무\n- `start` 를 한다면\n  1. `drive` 시스템을 실행한다\n"
	k, e := ko.KoCodec{}, en.ENCodec{}
	for _, bad := range [][2]string{{"- 종료판정", "- 판정"}, {"`advance` 이 아니면", "`done` 이면"}, {"- 관측", "- 행동"}, {"- 판정", "- 관측"}, {"    1. `sense` 한다\n    2. `advance` 이면 `again` 한다\n", ""}, {"`sense` 한다", "`drive` 시스템을 실행한다"}, {"`advance` 이면", "`missing` 이면"}, {"`halt` 한다", "`unknown`.`halt` 한다"}} {
		d, err := k.Encode([]byte(strings.Replace(kr, bad[0], bad[1], 1)), "motion.md")
		if err == nil && validate.Validate(d.AST) == nil {
			t.Fatalf("accepted %v", bad)
		}
	}
	var src string
	for _, lang := range []bool{true, false} {
		parse, input := k.Encode, kr
		if !lang {
			parse, input = e.Encode, eng
		}
		d, err := parse([]byte(input), "motion.md")
		if err != nil {
			t.Fatal(err)
		}
		if err = validate.Validate(d.AST); err != nil {
			t.Fatal(err)
		}
		code, err := gen.Generate(d.AST)
		if err != nil {
			t.Fatal(err)
		}
		if src != "" && code != src {
			t.Fatal("phase generation differs by locale")
		}
		src = code
	}
	dir := t.TempDir()
	repo, _ := filepath.Abs("../..")
	if err := demomod.Write(dir, "robot", repo); err != nil {
		t.Fatal(err)
	}
	host := `package robot
import ("testing";"errors";tm "github.com/tangine/tangine/go/pkg/tangine")
var log string
var count int
var fail string
var broken=errors.New("broken")
func sense(c tm.Context,_ tm.Backing)error{log+="O";count++;c.Set("seen",count);if fail=="O"{return broken};return nil}
func again(tm.Context,tm.Backing)error{log+="P";return nil}
func ready(c tm.Context,_ tm.Backing)(float64,any){log+="J";n,_:=c.Get("seen");if n==1{return 1,nil};return -1,nil}
func finished(c tm.Context,_ tm.Backing)(float64,any){log+="F";v,_:=c.Get("halted");if v==true{return 1,nil};return -1,nil}
func send(tm.Context,tm.Backing)error{log+="A";if fail=="A"{return broken};return nil}
func halt(c tm.Context,_ tm.Backing)error{log+="H";c.Set("halted",true);return nil}
func TestPhases(t *testing.T){
 for bad,want:=range map[string]string{"":"OJAFOPJHF","O":"O","A":"OJA"}{
 log,count,fail="",0,bad
 err:=Start(tm.NewContext(),nil)
 if log!=want || (bad=="" && err!=nil) || (bad!="" && err!=broken){t.Fatal(log,want,err)}
 }
}
`
	for name, body := range map[string]string{"motion.go": src, "host_test.go": host} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "-timeout", "10s", ".")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
}
