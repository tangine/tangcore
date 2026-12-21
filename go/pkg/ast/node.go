//ff:type feature=tangdown type=model
//ff:what Node — a case node registration (`` `x` is a ... rule ... ``)
package ast

// Node is a single node registered inside a Case.
type Node struct {
	Quantifier *Iteration `json:"quantifier,omitempty"`
	Name       string     `json:"name"`
	Role       Role       `json:"role"`
	Using      *Ref       `json:"using,omitempty"`    // nil implies a same-package function of the same name
	Checking   *Ref       `json:"checking,omitempty"` // target case, optionally alias-qualified; nil means "no checking clause"
	With       []string   `json:"with,omitempty"`     // Definitions term names
	Args       []DoArg    `json:"args,omitempty"`     // `{…}` rule arguments of the with clause (InSpecs), in source order
	Qualified  *float64   `json:"qualified,omitempty"`
	Grounds    []string   `json:"grounds,omitempty"` // ground fact names (evaluation-time external facts); distinct axis from With (declaration-time spec)
	Level      Level      `json:"level,omitempty"`
	Line       int        `json:"line"`
	Col        int        `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine    int        `json:"endLine,omitempty"` // line where the statement ends
	EndCol     int        `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	NameSpan   Span       `json:"nameSpan,omitzero"`
}
