//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestTranslateMarkdown — verify direct English and Korean translations with grouped systems and iteration
package check

import (
	"bytes"
	"strings"
	"testing"
)

func TestTranslateMarkdown(t *testing.T) {
	const intro = "\ufeff# 메모: keep `ctx` and 맥락\r\n\r\n~~~md\r\n## tangdown:주제\r\n- example\r\n~~~\r\n"
	const program = "## tangdown:Subject\n- this document is `motion` of `robot`\n" +
		"## tangdown:Cases\n- in case of `advance`\n  - Cycles are allowed.\n  - Alpha is ctx[\"alpha\"].\n  - Exponent is 2.\n  1. `ready` is a general rule\n  2. `clear` is a general rule\n  3. `clear` supports `ready` with force 0.5\n" +
		"- in case of `done`\n  1. `finished` is a general rule\n" +
		"## tangdown:Systems\n- System `drive` runs for at most 4 ticks\n  - Observe\n    1. do `sense`\n  - Judge\n    1. judge `advance`\n  - Act\n    1. do `send` when `advance`\n    2. do `halt` unless `advance`\n  - Stop\n    1. stop if `done`\n" +
		"## tangdown:Provides\n- provides `start`\n  1. execute system `drive`\n  2. for each `item` in ctx[\"rows\"]\n    1. do `show` with {text: \"do and 맥락\", value: ctx[\"item\"]}\n" +
		"# Notes\n[ctx](https://example.com)  "
	input := []byte(intro + strings.ReplaceAll(program, "\n", "\r\n"))
	ko, err := translateMarkdown("test.md", input, "ko")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{intro, "## tangdown:시스템", "  - 관측", "  - 행동", "  - 종료판정", "지지한다", "맥락[\"rows\"] 의 각 `item` 에 대하여", "\"do and 맥락\"", "[ctx](https://example.com)  "} {
		if !bytes.Contains(ko, []byte(want)) {
			t.Errorf("missing %q", want)
		}
	}
	if bytes.Count(ko, []byte("\r\n")) != bytes.Count(input, []byte("\r\n")) || bytes.HasSuffix(ko, []byte("\n")) {
		t.Error("changed line endings")
	}
	same, err := translateMarkdown("test.md", ko, "ko")
	if err != nil || !bytes.Equal(same, ko) {
		t.Fatal("same language", err)
	}
	en, err := translateMarkdown("test.md", ko, "en")
	if err != nil || !bytes.Equal(en, input) {
		t.Fatalf("round trip: %v\n%s", err, en)
	}
	if _, err = translateMarkdown("test.md", ko, "ja"); err == nil {
		t.Error("unsupported language")
	}
	if _, err = translateMarkdown("test.md", []byte("## tangdown:주제\n- invalid"), "en"); err == nil {
		t.Error("invalid source")
	}
}

func TestTranslateExternalModule(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `use` of `client`\n## tangdown:See\n- see `lib` from `example.org/library`\n## tangdown:Cases\n- in case of `ok`\n  1. `enabled` is a general rule checking `lib`.`Ready`\n## tangdown:Provides\n- provides `start`\n  1. do `lib`.`Prepare` when `ok`\n  2. execute system `lib`.`Run`\n"
	ko, err := translateMarkdown("use.md", []byte(src), "ko")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ko), "`lib`.`Run` 시스템을 실행한다") {
		t.Fatal(string(ko))
	}
	en, err := translateMarkdown("use.md", ko, "en")
	if err != nil {
		t.Fatal(err)
	}
	if string(en) != src {
		t.Fatal(string(en))
	}
}
