//ff:type feature=tangdown type=model
//ff:what enKeywords — the EN keywords (TANGEUL.en.md §Parsing grammar) that open a statement's clause
package parser

// enKeywords is the EN keyword set of TANGEUL.en.md (§Parsing grammar,
// Keywords). Text left after a complete statement that starts with one of
// them opens a clause of the statement that is broken (TGP-014), not text
// left over (TGP-015) — trailOrMiss.
var enKeywords = map[string]bool{
	"this": true, "document": true, "see": true, "means": true, "reads": true, "as": true,
	"is": true, "a": true, "an": true, "from": true, "general": true, "rule": true,
	"counter": true, "except": true, "case": true, "define": true, "the": true, "using": true, "uses": true,
	"checking": true, "with": true, "qualified": true, "supports": true, "attacks": true, "force": true,
	"provides": true, "required": true, "run": true, "check": true, "do": true,
	"don't": true, "not": true, "when": true, "unless": true, "once": true, "undo": true,
	"into": true, "supersedes": true, "level": true, "fail": true, "review": true,
	"grounded": true, "on": true, "every": true, "until": true, "has": true, "if": true,
	"at": true, "least": true, "above": true, "less": true, "than": true, "most": true,
	"certain": true, "and": true, "in": true, "of": true, "order": true, "supersede": true,
}
