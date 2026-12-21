//ff:type feature=tangdown type=model
//ff:what InlineRule — a tangdown:Rules entry (`` `name` uses <func> [with …] [grounded on …] ``)
package ast

// InlineRule is a single entry of the tangdown:Rules section: a host rule
// declaration. The atomic judgment is the host rule function (Using); the
// with clause injects Backing (definition terms and `{…}` rule arguments) and
// the grounded clause names evaluation-time external facts.
type InlineRule struct {
	Name     string   `json:"name"`
	Using    *Ref     `json:"using,omitempty"`
	With     []string `json:"with,omitempty"`
	Args     []DoArg  `json:"args,omitempty"` // `{…}` rule arguments of the with clause (InSpecs), in source order
	Grounds  []string `json:"grounds,omitempty"`
	Line     int      `json:"line"`
	Col      int      `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine  int      `json:"endLine,omitempty"` // line where the statement ends
	EndCol   int      `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	NameSpan Span     `json:"nameSpan,omitzero"`
}
