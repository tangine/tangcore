//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderStmtExtra — round-trip statement forms absent from the fixture corpus
package en

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
	"github.com/tangine/tangcore/go/pkg/tangeul"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestRenderStmtExtra covers statement forms the fixtures do not exercise — struct
// definitions with `has` fields, a node with `with`+`qualified`, `checking`,
// rule arguments (a {…} block in a Rules host entry's and a case node's with
// clause, before or after the terms), nested object/array do arguments,
// several do outputs,
// require-as-type, provides do statements (once with a certainty gate, unless,
// and an unconditional do with with/into clauses), numbered body markers, and
// internal do statements (when, unless, unconditional) under `on <event>` and
// `every` heads — by
// encoding a synthetic document, rendering it (mode 2), re-parsing, and asserting
// the AST is unchanged up to Line.
func TestRenderStmtExtra(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `demo` of `p`\n\n" +
		"## tangdown:See\n- see `p` from `pkg/p`\n\n" +
		"## tangdown:Definitions\n" +
		"- `threshold` means 10 as `p`.`T`\n" +
		"- `applicant` means\n" +
		"  - has `income` as Currency\n" +
		"  - has `spec` as `p`.`Spec`\n\n" +
		"## tangdown:Rules\n" +
		"- `pw ok` uses `auth`.`VerifyPassword` with {password-hash: ctx[\"user\"][\"password-hash\"], password: ctx[\"request\"][\"password\"]}\n" +
		"- `listed` uses `p`.`listed` with {tags: [\"a\", 2, {k: ctx[\"x\"]}]} and `threshold`\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `can go`\n" +
		"  1. `user` is required\n" +
		"  2. `age` is required as Integer\n" +
		"  3. `ok` is a general rule using `p`.`check` with `threshold` qualified 0.75\n" +
		"  4. `bad` is a counter rule using `p`.`isBad`\n" +
		"  5. `warn` is an except rule using `p`.`warn` with `threshold` and {limit: 3, by: {id: ctx[\"user\"][\"id\"], set: []}} qualified 0.5\n" +
		"  6. don't `ok` when `bad`\n" +
		"- in case of `can sub`\n" +
		"  1. `x` is required\n" +
		"  2. `y` is a general rule checking `can go`\n\n" +
		"## tangdown:Provides\n" +
		"- provides `entry`\n" +
		"  1. `user` is required\n" +
		"  2. do `p`.`act` once when `can go` if at least 80% certain\n" +
		"  3. do `p`.`sub` unless `can sub`\n" +
		"  4. do `p`.`audit` with {by: ctx[\"user\"]} into {entry: ctx[\"log\"]}\n" +
		"  5. do `auth`.`IssueToken` with {claims: {id: ctx[\"user\"][\"id\"], roles: [{a: 1}, {a: ctx[\"x\"]}], meta: {}}} into {token: ctx[\"mt\"], hash: ctx[\"mt-hash\"][\"v\"]} when `can go`\n\n" +
		"## tangdown:Internal\n" +
		"- on `p`.`event`\n" +
		"  1. do `p`.`tick` when `can go`\n" +
		"  2. do `p`.`warn` unless `can sub`\n" +
		"- every 30s until `can go`\n" +
		"  1. do `p`.`poll` once\n"

	d, err := ENCodec{}.Encode([]byte(src), "extra.md")
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	rendered, err := doc.Render(d, ENCodec{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	reparsed, err := parser.ParseSource(string(rendered), d.AST.Path)
	if err != nil {
		t.Fatalf("re-parse failed: %v\n---\n%s", err, rendered)
	}
	if !tangeul.EqualIgnoringLine(d.AST, reparsed) {
		t.Errorf("re-parsed AST differs\n--- rendered ---\n%s", rendered)
	}
}
