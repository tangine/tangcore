//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestRecursiveCase — parse both locales, render the declaration and run the generated case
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

func TestRecursiveCase(t *testing.T) {
	english := "## tangdown:Subject\n- this document is `motion` of `robot`\n\n## tangdown:Cases\n- in case of `advance`\n  - Cycles are allowed.\n  - Alpha is 1.5.\n  - Exponent is 2.\n  1. `free` is a general rule\n  2. `obstacle` is a counter rule\n  3. `noise` is a counter rule\n  4. don't `free` when `obstacle`\n  5. don't `obstacle` when `noise`\n  6. don't `noise` when `obstacle`\n\n- in case of `plain`\n  1. `free` is a general rule\n\n- in case of `scaled`\n  - Exponent is 2.\n  - Alpha is 1.5.\n  1. `free` is a general rule\n  2. `obstacle` is a counter rule\n  3. don't `free` when `obstacle`\n"
	korean := "## tangdown:주제\n- 이 문서는 `robot` 의 `motion` 이다\n\n## tangdown:사안\n- `advance` 의 경우에\n  - 순환 가능하다.\n  - 알파는 1.5이다.\n  - 지수는 2이다.\n  1. `free` 는 일반 규칙이다\n  2. `obstacle` 은 반박 규칙이다\n  3. `noise` 는 반박 규칙이다\n  4. `obstacle` 이면 `free` 무효다\n  5. `noise` 이면 `obstacle` 무효다\n  6. `obstacle` 이면 `noise` 무효다\n\n- `plain` 의 경우에\n  1. `free` 는 일반 규칙이다\n\n- `scaled` 의 경우에\n  - 지수는 2이다.\n  - 알파는 1.5이다.\n  1. `free` 는 일반 규칙이다\n  2. `obstacle` 은 반박 규칙이다\n  3. `obstacle` 이면 `free` 무효다\n"
	english += "\n- in case of `dynamic`\n  - Cycles are allowed.\n  - Alpha is ctx[\"tune\"][\"alpha\"].\n  - Exponent is ctx[\"power\"].\n" + strings.Split(strings.Split(english, "  - Exponent is 2.\n")[1], "\n\n")[0] + "\n"
	korean += "\n- `dynamic` 의 경우에\n  - 순환 가능하다.\n  - 알파는 맥락[\"tune\"][\"alpha\"] 이다.\n  - 지수는 맥락[\"power\"] 이다.\n" + strings.Split(strings.Split(korean, "  - 지수는 2이다.\n")[1], "\n\n")[0] + "\n"
	english += "\n- in case of `supported`\n  1. `noise` is a general rule\n  2. `free` is a general rule\n  3. `obstacle` is a general rule\n  4. `free` supports `noise`\n  5. `obstacle` supports `noise` with force 0.5\n"
	korean += "\n- `supported` 의 경우에\n  1. `noise` 는 일반 규칙이다\n  2. `free` 는 일반 규칙이다\n  3. `obstacle` 은 일반 규칙이다\n  4. `free` 면 `noise` 를 지지한다\n  5. `obstacle` 이면 `noise` 를 0.5의 세기로 지지한다\n"
	ec, kc := en.ENCodec{}, ko.KoCodec{}
	if _, err := ec.Encode([]byte(strings.Replace(english, "Cycles are allowed.", "Cycles are allowed.\n  - Cycles are allowed.", 1)), "motion.md"); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := kc.Encode([]byte(strings.Replace(korean, "순환 가능하다.", "순환 가능하다.\n  - 순환 가능하다.", 1)), "motion.md"); err == nil {
		t.Fatal("duplicate accepted")
	}
	for _, bad := range []string{"알파는 0이다.", "지수는 -2이다.", "알파는 NaN이다.", "지수는 1이다.\n  - 지수는 3이다.", "알파는 1이다.\n  - 알파는 2이다."} {
		if _, err := kc.Encode([]byte(strings.Replace(korean, "알파는 1.5이다.", bad, 1)), "motion.md"); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{"  1. Cycles are allowed.", "  1. `free` is a general rule\n  - Alpha is 2."} {
		if _, err := ec.Encode([]byte(strings.Split(english, "  - Cycles")[0]+bad+"\n"), "motion.md"); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{`Alpha is ctx["a"].`, `Exponent is ctx[""].`, `Exponent is ctx["a"]["b"]["c"].`, `Exponent is ctx["a"]+1.`} {
		if _, err := ec.Encode([]byte(strings.Replace(english, "Exponent is ctx[\"power\"].", bad, 1)), "motion.md"); err == nil {
			t.Fatal(bad)
		}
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
			if len(b.Ref.Path) != 3 || b.Ref.Path[1] < 5 {
				continue
			}
			a, ae := ec.RenderStmt(d, b.Ref)
			k, ke := kc.RenderStmt(d, b.Ref)
			if ae != nil || ke != nil || !strings.Contains(english, "- "+a) || !strings.Contains(korean, "- "+k) {
				t.Fatal(a, k, ae, ke)
			}
			found++
		}
		code, err := gen.Generate(d.AST)
		if err != nil || found != 8 || strings.Count(code, "tangine.Recursive") != 2 {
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
import("testing";"math";tm "github.com/tangine/tangine/go/pkg/tangine")
func free(tm.Context,tm.Backing)(float64,any){return 1,"road"}
func obstacle(tm.Context,tm.Backing)(float64,any){return .8,nil}
func noise(tm.Context,tm.Backing)(float64,any){return .4,nil}
func TestMotion(t *testing.T){
 ctx:=tm.NewContext()
 if _,_,err:=tangdownCaseVerdict(dynamicGraph,ctx);err==nil{t.Fatal("missing alpha")}
 ctx.Set("tune",map[string]any{"alpha":1.5})
 for _,bad:=range []any{nil,0,-1,"2",true,math.NaN(),math.Inf(1)} {
 ctx.Set("power",bad)
 if _,_,err:=tangdownCaseVerdict(dynamicGraph,ctx);err==nil{t.Fatal("bad exponent",bad)}
 }
 ctx.Set("power",int64(2))
 if v,_:=CheckingSupported(ctx,nil); math.Abs(v-.75)>1e-12{t.Fatal("support",v)}
 v,e:=CheckingAdvance(ctx,nil)
 // .8 squared exceeds 1.5*.4, so noise settles below zero and emits no attack.
 want:=(1.5-.64)/(1.5+.64)
 if math.Abs(v-want)>1e-11 || e!="road"{t.Fatal(v,e)}
 if dv,_:=CheckingDynamic(ctx,nil);math.Abs(dv-want)>1e-11{t.Fatal(dv,want)}
 ctx.Set("power",1)
 if dv,_:=CheckingDynamic(ctx,nil);math.Abs(dv-want)<1e-6{t.Fatal("stale option")}
 if tangdownCaseOptions[dynamicGraph].N!=0{t.Fatal("mutated shared options")}
 if tangdownCaseOptions[plainGraph]!=(tm.EvalOption{}) {t.Fatal("leaked option")}
 if v,_:=CheckingScaled(ctx,nil);math.Abs(v-(2/(1+.64/1.5)-1))>1e-12{t.Fatal(v)}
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
