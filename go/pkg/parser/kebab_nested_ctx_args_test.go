//ff:func feature=tangdown type=parser control=sequence
//ff:what TestKebabNestedCtxArgs — kebab-case names and ctx references nested in objects and arrays parse in rule and do blocks
package parser

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestKebabNestedCtxArgs(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `k` of `p`\n\n## tangdown:See\n- see `auth` from `app/auth`\n\n## tangdown:Rules\n" +
		"- `ok` uses `auth`.`Verify` with {password-hash: ctx[\"user\"][\"password-hash\"], claims: {id: ctx[\"u\"][\"id\"]}, items: [{a: ctx[\"x\"]}, ctx[\"y\"][\"z\"]]}\n\n" +
		"## tangdown:Cases\n- in case of `c`\n  1. `ok` is a general rule\n\n## tangdown:Provides\n- provides `p`\n" +
		"  1. do `auth`.`Issue` with {user-agent: {user-agent: ctx[\"r\"][\"ua\"]}} into {token-hash: ctx[\"u\"][\"token-hash\"]} when `c`\n"
	doc, err := ParseSource(src, "k.md")
	if err != nil {
		t.Fatal(err)
	}
	r := doc.Rules[0].Args
	if r[0].Name != "password-hash" || r[0].Sub != "password-hash" || r[1].Items[0].Kind != ast.CtxArg || r[2].Items[0].Items[0].Value != "x" || r[2].Items[1].Sub != "z" {
		t.Fatalf("rule args = %+v", r)
	}
	e := doc.Provides[0].Execs[0]
	if e.Args[0].Name != "user-agent" || e.Args[0].Items[0].Name != "user-agent" || e.Outputs[0].Name != "token-hash" || e.Outputs[0].Sub != "token-hash" {
		t.Fatalf("do = %+v", e)
	}
}
