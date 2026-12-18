//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestSystem — parse both locales, render the declaration and run the generated case
package gen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/internal/demomod"
	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/gen"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/stream"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

func TestSystem(t *testing.T) {
	english := "## tango:Subject\n- this document is `motion` of `robot`\n## tango:Cases\n- in case of `advance`\n  - Alpha is ctx[\"alpha\"].\n  1. `move` is a general rule\n- in case of `done`\n  1. `finished` is a general rule\n- in case of `cancel`\n  1. `cancelled` is a general rule\n## tango:Systems\n- System `MNIST` runs for at most 3 ticks\n  1. judge `advance`\n  2. stop if `done`\n  3. stop if `cancel`\n## tango:Provides\n- provides `start`\n  1. execute system `MNIST`\n"
	korean := "## tango:주제\n- 이 문서는 `robot` 의 `motion` 이다\n## tango:사안\n- `advance` 의 경우에\n  - 알파는 맥락[\"alpha\"] 이다.\n  1. `move` 는 일반 규칙이다\n- `done` 의 경우에\n  1. `finished` 는 일반 규칙이다\n- `cancel` 의 경우에\n  1. `cancelled` 는 일반 규칙이다\n## tango:시스템\n- `MNIST` 시스템은 최대 3틱 동안\n  1. `advance` 판정한다\n  2. `done` 이면 종료한다\n  3. `cancel` 이면 종료한다\n## tango:업무\n- `start` 를 한다면\n  1. `MNIST` 시스템을 실행한다\n"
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
import ("testing";tm "github.com/toulminhq/toulmin/go/pkg/toulmin")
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
