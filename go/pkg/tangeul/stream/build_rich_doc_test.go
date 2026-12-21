//ff:func feature=tangdown type=util control=sequence
//ff:what buildRichDoc — a Doc fixture exercising every section, prose, gates, with/qualified/checking
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildRichDoc covers the paths the transfer fixture omits: a prose block, a
// const Definition with an `as` spec reference plus a struct Definition, a Rules
// inline rule with a nested condition tree, an in-case node carrying `with`,
// another carrying `checking` (a forward case) and a qualifier, a do edge with a
// confidence gate, endpoint checks, and both Internal trigger kinds.
func buildRichDoc() *doc.Doc {
	qual := 0.8
	a := &ast.Document{Package: "p", Subject: "sys"}
	a.Sees = []ast.See{{Alias: "sensor", Package: "robot/sensor"}}
	a.Defs = []ast.Definition{
		{Name: "serve temperature", Kind: ast.ConstDef, Value: "65°C", SpecRef: &ast.Ref{Alias: "sensor", Name: "Temperature"}},
		{Name: "config", Kind: ast.StructDef, Fields: []ast.Field{{Name: "host", Type: "Text"}, {Name: "port", Type: "Integer"}}},
	}
	a.Rules = []ast.InlineRule{{Name: "ready", Using: &ast.Ref{Alias: "sensor", Name: "isReady"}, With: []string{"serve temperature"}}}
	a.Cases = []ast.Case{
		{
			Name:     "can serve",
			Requires: []ast.Require{{Field: "user", Type: "Text"}},
			Nodes: []ast.Node{
				{Name: "brewing complete", Role: ast.GeneralRule, Using: &ast.Ref{Alias: "sensor", Name: "isComplete"}},
				{Name: "low temperature", Role: ast.ExceptRule, Using: &ast.Ref{Alias: "sensor", Name: "temperatureLow"}, With: []string{"serve temperature"}},
				{Name: "authenticate", Role: ast.GeneralRule},
				{Name: "composed", Role: ast.GeneralRule, Checking: &ast.Ref{Name: "can check"}, Qualified: &qual},
			},
			Attacks: []ast.Attack{{Target: "brewing complete", Attacker: "low temperature"}},
			Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "sensor", Name: "serve"}, Node: "brewing complete", Once: true, Certainty: &ast.Certainty{Op: "at least", Percent: 75}},
				{Kind: ast.DoExec, Func: &ast.Ref{Name: "report"}, Node: "authenticate"},
			},
		},
		{
			Name:  "can check",
			Nodes: []ast.Node{{Name: "ok", Role: ast.GeneralRule, Using: &ast.Ref{Alias: "sensor", Name: "ping"}}},
			Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Alias: "sensor", Name: "ack"}, Node: "ok", Once: true}},
		},
	}
	a.Provides = []ast.Endpoint{{Name: "serve", Requires: []ast.Require{{Field: "user"}}, Runs: []string{"can serve"}, Checks: []string{"can check"}}}
	a.Internals = []ast.Internal{
		{Kind: ast.EveryTick, Interval: "1s", Until: "can check", Runs: []string{"can serve"}},
		{Kind: ast.OnEvent, Event: "sensor.buttonPress", Runs: []string{"can serve"}, Checks: []string{"can check"}},
	}

	var src []byte
	var blocks []doc.Block
	add := func(kind doc.BlockKind, ref doc.StmtRef) {
		off := uint32(len(src))
		src = append(src, '-', '-', '-', '-')
		blocks = append(blocks, doc.Block{Kind: kind, Span: doc.Span{Off: off, Len: 4}, Ref: ref})
	}
	sr := func(sec tangine.SectionCode, p ...int) doc.StmtRef { return doc.StmtRef{Sec: sec, Path: p} }

	add(doc.SectionBlock, sr(tangine.SectionSubject))
	add(doc.StmtBlock, sr(tangine.SectionSubject))
	add(doc.ProseBlock, doc.StmtRef{})
	add(doc.SectionBlock, sr(tangine.SectionSee))
	add(doc.StmtBlock, sr(tangine.SectionSee, 0))
	add(doc.SectionBlock, sr(tangine.SectionDefinitions))
	add(doc.StmtBlock, sr(tangine.SectionDefinitions, 0))
	add(doc.StmtBlock, sr(tangine.SectionDefinitions, 1))
	add(doc.StmtBlock, sr(tangine.SectionDefinitions, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionDefinitions, 1, 1))
	add(doc.SectionBlock, sr(tangine.SectionRules))
	add(doc.StmtBlock, sr(tangine.SectionRules, 0))
	add(doc.SectionBlock, sr(tangine.SectionCases))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 0, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 1))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 2))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 3))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 2, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 3, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 3, 1))
	add(doc.StmtBlock, sr(tangine.SectionCases, 1))
	add(doc.StmtBlock, sr(tangine.SectionCases, 1, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 1, 3, 0))
	add(doc.SectionBlock, sr(tangine.SectionProvides))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 0, 0))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 2, 0))
	add(doc.SectionBlock, sr(tangine.SectionInternal))
	add(doc.StmtBlock, sr(tangine.SectionInternal, 0))
	add(doc.StmtBlock, sr(tangine.SectionInternal, 0, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionInternal, 1))
	add(doc.StmtBlock, sr(tangine.SectionInternal, 1, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionInternal, 1, 2, 0))

	return &doc.Doc{AST: a, Source: src, Blocks: blocks}
}
