//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestRecursiveCase — parse both locales, render the declaration and run the generated case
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

func TestRecursiveCase(t *testing.T) {
	english := "## tango:Subject\n- this document is `motion` of `robot`\n\n## tango:Cases\n- in case of `advance`\n  1. Cycles are allowed.\n  2. `free` is a general rule\n  3. `obstacle` is a counter rule\n  4. `noise` is a counter rule\n  5. don't `free` when `obstacle`\n  6. don't `obstacle` when `noise`\n  7. don't `noise` when `obstacle`\n\n- in case of `plain`\n  1. `free` is a general rule\n"
	korean := "## tango:주제\n- 이 문서는 `robot` 의 `motion` 이다\n\n## tango:사안\n- `advance` 의 경우에\n  1. 순환 가능하다.\n  2. `free` 는 일반 규칙이다\n  3. `obstacle` 은 반박 규칙이다\n  4. `noise` 는 반박 규칙이다\n  5. `obstacle` 이면 `free` 무효다\n  6. `noise` 이면 `obstacle` 무효다\n  7. `obstacle` 이면 `noise` 무효다\n\n- `plain` 의 경우에\n  1. `free` 는 일반 규칙이다\n"
	ec, kc := en.ENCodec{}, ko.KoCodec{}
	if _, err := ec.Encode([]byte(strings.Replace(english, "Cycles are allowed.", "Cycles are allowed.\n  2. Cycles are allowed.", 1)), "motion.md"); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := kc.Encode([]byte(strings.Replace(korean, "순환 가능하다.", "순환 가능하다.\n  2. 순환 가능하다.", 1)), "motion.md"); err == nil {
		t.Fatal("duplicate accepted")
	}
	var src string
	for _, kr := range []bool{false, true} {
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
			t.Fatal("unsupported binary conversion silently lost the declaration")
		}
		found := 0
		for _, b := range d.Blocks {
			if len(b.Ref.Path) != 3 || b.Ref.Path[1] != 5 {
				continue
			}
			a, ae := ec.RenderStmt(d, b.Ref)
			k, ke := kc.RenderStmt(d, b.Ref)
			if ae != nil || ke != nil || a != "Cycles are allowed." || k != "순환 가능하다." {
				t.Fatal(a, k, ae, ke)
			}
			found++
		}
		code, err := gen.Generate(d.AST)
		if err != nil || found != 1 || strings.Count(code, "toulmin.Recursive") != 1 {
			t.Fatal(found, err, code)
		}
		if src != "" && src != code {
			t.Fatal("locale changed generated Go")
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
import("testing";"math";tm "github.com/toulminhq/toulmin/go/pkg/toulmin")
func free(tm.Context,tm.Backing)(float64,any){return 1,"road"}
func obstacle(tm.Context,tm.Backing)(float64,any){return .8,nil}
func noise(tm.Context,tm.Backing)(float64,any){return .4,nil}
func TestMotion(t *testing.T){
 ctx:=tm.NewContext()
 v,e:=CheckingAdvance(ctx,nil)
 want:=2/(1+math.Sqrt(1.06)-.4)-1
 if math.Abs(v-want)>1e-11 || e!="road"{t.Fatal(v,e)}
 if tangoCaseMethods[plainGraph]!=tm.Matrix {t.Fatal("leaked option")}
 if v,_:=CheckingPlain(ctx,nil);v!=1{t.Fatal(v)}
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
