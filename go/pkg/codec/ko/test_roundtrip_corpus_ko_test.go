//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRoundtripCorpusKo — every positive EN/KO example decodes to KO (mode 2), re-encodes, validates, and keeps its AST
package ko

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/en"
	"github.com/tangine/tangcore/go/pkg/tangeul"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
	"github.com/tangine/tangcore/go/pkg/validate"
)

// TestRoundtripCorpusKo encodes each positive example with its authoring codec
// (d1), renders it as a KO audit view (`decode --locale ko`), re-encodes that
// with the KO codec (d2), and requires d2 to validate and to equal d1 up to
// Line. Sources: test/*.md (not bad-*), parser/testdata positives, codec/ko
// testdata, the examples embedded in TANGEUL.en.md / TANGEUL.ko.md, and inline
// edge cases (qualified events, definition literals that need quoting).
func TestRoundtripCorpusKo(t *testing.T) {
	srcs := map[string]string{
		"inline/qualified-event.md": "## tangdown:Subject\n- this document is `ev` of `p`\n\n## tangdown:Rules\n- `r` uses `f`\n\n## tangdown:Cases\n- in case of `work`\n  1. `r` is a general rule\n\n## tangdown:Internal\n- on `sensor`.`buttonPress`\n  1. do `press` when `work`\n- on `access`.complete\n  1. do `deny` unless `work`\n- on start\n  1. do `boot`\n- every 1h30m\n  1. do `tick` once when `work` if at least 75% certain\n",
		"inline/literals-ko.md":     "## tangdown:주제\n- 이 문서는 `p` 의 `q` 이다\n\n## tangdown:정의\n- `별명` 은 \"하늘 을\" 을 뜻한다\n- `마을 이름` 은 \"마을을\" 을 뜻한다\n- `구분` 은 \"다음\" 을 뜻한다\n\n## tangdown:규칙\n- `r` 은 `f` 쓰는 규칙이다\n- `s` 는 `f` 쓰는 규칙이다\n- `u` 는 `f` 쓰는 규칙이다\n\n## tangdown:사안\n- `c` 의 경우에\n  1. `r` 은 일반 규칙이다\n- `second` 의 경우에\n  1. `s` 는 일반 규칙이다\n- `third` 의 경우에\n  1. `u` 는 일반 규칙이다\n",
		"inline/literals-en.md":     "## tangdown:Subject\n- this document is `q` of `p`\n\n## tangdown:Definitions\n- `nick` means sky blue\n- `town` means 마을을\n\n## tangdown:Rules\n- `r` uses `f`\n- `s` uses `f`\n\n## tangdown:Cases\n- in case of `c`\n  1. `r` is a general rule\n- in case of `second`\n  1. `s` is a general rule\n",
	}
	var paths []string
	for _, g := range []string{"../../../test/*.md", "testdata/*.md"} {
		m, _ := filepath.Glob(g)
		paths = append(paths, m...)
	}
	paths = append(paths, "../../parser/testdata/transfer.md", "../../parser/testdata/grounded.md", "../../parser/testdata/supersede_level.md", "../../parser/testdata/nocases.md", "../../parser/testdata/nocases_required.md")
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		srcs[p] = string(b)
	}
	for _, spec := range []struct{ path, header string }{{"../../../../TANGEUL.ko.md", "## tangdown:주제"}, {"../../../../TANGEUL.en.md", "## tangdown:Subject"}} {
		b, _ := os.ReadFile(spec.path)
		for i, blk := range tangdownDocBlocks(string(b), spec.header) {
			srcs[spec.path+"#"+string(rune('a'+i))] = blk
		}
	}
	skip := map[string]bool{"README.md": true, "access-en.md": true, "access-ko.md": true, "americano-en.md": true, "americano-ko.md": true, "quest_gate-en.md": true, "quest_gate-ko.md": true, "struck-ko.md": true}
	for name, src := range srcs {
		base := filepath.Base(name)
		if skip[base] || strings.HasPrefix(base, "bad-") {
			continue
		}
		var codec doc.Codec = en.ENCodec{}
		if strings.Contains(src, "## tangdown:주제") {
			codec = KoCodec{}
		}
		d1, err := codec.Encode([]byte(src), name)
		if err == nil {
			err = validate.Validate(d1.AST)
		}
		if err != nil {
			t.Errorf("%s: source encode/validate: %v", name, err)
			continue
		}
		rendered, err := doc.Render(d1, KoCodec{})
		if err != nil {
			t.Errorf("%s: KO render: %v", name, err)
			continue
		}
		d2, err := KoCodec{}.Encode(rendered, name)
		if err == nil {
			err = validate.Validate(d2.AST)
		}
		if err != nil {
			t.Errorf("%s: KO re-encode/validate: %v\n---\n%s", name, err, rendered)
			continue
		}
		if !tangeul.EqualIgnoringLine(d1.AST, d2.AST) {
			t.Errorf("%s: KO-rendered AST differs from the source\n--- rendered ---\n%s", name, rendered)
		}
	}
}
