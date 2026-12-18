package gen_test

import (
	"github.com/toulminhq/tangocore/go/internal/demomod"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/gen"
	"github.com/toulminhq/tangocore/go/pkg/validate"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const tickRatesDoc = "## tango:주제\n- 이 문서는 `robot` 의 `motion` 이다\n## tango:사안\n- `advance` 의 경우에\n  - 이전판정을 60% 유지한다.\n  1. `move` 는 일반 규칙이다\n  2. `free` 는 일반 규칙이다\n  3. `obstacle` 는 반박 규칙이다\n  4. `free` 면 `move` 를 50% 지지한다\n     - 틱을 반복할수록 20% 강화한다.\n     - 최대 80%까지\n  5. `obstacle` 이면 `move` 를 50% 반박한다\n     - 틱을 반복할수록 20% 약화한다.\n     - 최소 20%까지\n     - 틱을 반복할 수록 10% 회복한다.\n- `done` 의 경우에\n  1. `finished` 는 일반 규칙이다\n## tango:시스템\n- `robot` 시스템은 최대 3틱 동안\n  1. `advance` 판정한다\n  2. `done` 이면 종료한다\n## tango:업무\n- `start` 를 한다면\n  1. `robot` 시스템을 실행한다\n"

func TestTickRates(t *testing.T) {
	k := ko.KoCodec{}
	d, e := k.Encode([]byte(tickRatesDoc), "motion.md")
	if e != nil {
		t.Fatal(e)
	}
	if e = validate.Validate(d.AST); e != nil {
		t.Fatal(e)
	}
	src, e := gen.Generate(d.AST)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	repo, _ := filepath.Abs("../..")
	if e = demomod.Write(dir, "robot", repo); e != nil {
		t.Fatal(e)
	}
	host := `package robot
import("testing";"math";tm "github.com/toulminhq/toulmin/go/pkg/toulmin")
func move(tm.Context,tm.Backing)(float64,any){return 0,nil}
func free(tm.Context,tm.Backing)(float64,any){return 1,nil}
func obstacle(tm.Context,tm.Backing)(float64,any){return 1,nil}
func finished(tm.Context,tm.Backing)(float64,any){return -1,nil}
func TestRates(t *testing.T){
 c:=tm.NewContext()
 if e:=Start(c,nil);e!=nil{t.Fatal(e)}
 raw,_:=c.Get("judgments")
 v:=raw.(map[string]any)["advance"].(map[string]any)["verdict"].(float64)
 want:=.6*(.4*.2/2)+.4*(.72-.33)/(1+.72+.33)
 if math.Abs(v-want)>1e-10{t.Fatal(v,want)}
}`
	for name, content := range map[string]string{"motion.go": src, "host_test.go": host} {
		if e = os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); e != nil {
			t.Fatal(e)
		}
	}
	cmd := exec.Command("go", "test", "-timeout", "10s", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", out, e)
	}
}
func TestInvalidTickRates(t *testing.T) {
	for _, p := range [][2]string{{"최대 80%", "최대 201%"}, {"60%", "101%"}, {"최대 80%", "최대 40%"}, {"최소 20%", "최소 60%"}, {"최대 80%까지", "틱을 반복할수록 30% 약화한다."}, {"50% 반박", "110% 반박"}, {"최대 80%까지", "최소 20%까지"}, {"최대 80%까지", "틱을 반복할수록 10% 강화한다."}} {
		s := strings.Replace(tickRatesDoc, p[0], p[1], 1)
		if _, e := (ko.KoCodec{}).Encode([]byte(s), "bad.md"); e == nil {
			t.Errorf("accepted %v", p)
		}
	}
}
