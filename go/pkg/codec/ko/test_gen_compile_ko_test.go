//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestGenCompileKo — a KO-authored Hangul-named document encodes, generates valid romanized Go (case graphs, host rule binding, checking wrappers), and go build's in an isolated module
package ko

import (
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/internal/demomod"
	"github.com/tangine/tangcore/go/pkg/gen"
)

// TestGenCompileKo proves the full KO authoring → codegen → compile path
// (plans/tangdown-ko §7 step 7, exercising the Phase 006 RR romanization): a
// self-contained Korean surface whose case, rule, definition and provides names are
// all Hangul is encoded by the KO codec, its AST fed to gen.Generate, and the result
// must be gofmt-clean, contain the romanized case graphs, checking wrappers and
// the host rule's expression function, and actually go
// build in a throwaway module that replaces this repo locally. The document is
// judgment-only: gen rejects do statements in a provides body (the generated
// endpoint structure is not decided), and a require-only endpoint renders no
// function, so no exported endpoint is expected. It has no 내부 section: an
// internal body now holds only do statements, whose generated structure is
// being restructured in gen. Before the RR fix every
// Hangul name collapsed to "_" and the output could not compile.
func TestGenCompileKo(t *testing.T) {
	src := strings.Join([]string{
		"## tangdown:주제", "- 이 문서는 `p` 의 `demo` 이다", "",
		"## tangdown:참조", "- `expression` 은 `tangstd/expression` 에서 참조한다", "",
		"## tangdown:정의", "- `기준값` 는 5 를 뜻한다", "",
		"## tangdown:규칙", "- `자격` 은 {value: 맥락[\"점수\"], target: 5} 을 기준으로 하는 `expression`.`IsAtLeast` 쓰는 규칙이다", "",
		"## tangdown:사안",
		"- `출금 가능` 의 경우에",
		"  1. `금액` 는 필수다",
		"  2. `자격` 은 일반 규칙이다", "",
		"- `입금 확인` 의 경우에",
		"  1. `승인` 은 `출금 가능` 판정 쓰는 일반 규칙이다", "",
		"## tangdown:업무",
		"- `출금` 를 한다면",
		"  1. `금액` 는 필수다",
		"- `조회` 를 한다면",
		"  1. `계좌` 는 필수다", "",
	}, "\n")

	d, err := KoCodec{}.Encode([]byte(src), "hangul-ko.md")
	if err != nil {
		t.Fatalf("KO Encode: %v", err)
	}
	out, err := gen.Generate(d.AST)
	if err != nil {
		t.Fatalf("gen.Generate: %v", err)
	}
	if _, err := format.Source([]byte(out)); err != nil {
		t.Fatalf("generated source is not gofmt-parseable: %v\n--- source ---\n%s", err, out)
	}
	for _, want := range []string{"func newChulgeumGaneungGraph(", "func CheckingChulgeumGaneung(", "func newIpgeumHwakinGraph(", "expression.IsAtLeast"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected romanized identifier %q in output:\n%s", want, out)
		}
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "demo.go"), []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	repoRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(dir, "demo", repoRoot); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	cmdOut, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s\n--- generated source ---\n%s", err, cmdOut, out)
	}
}
