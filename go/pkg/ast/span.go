//ff:type feature=tangdown type=model
//ff:what Span — the source range of a sub-element of a statement (a name, a reference, an argument key or value)
package ast

// Span is the source range of a part of a statement — a backtick name with
// its backticks, an alias-qualified reference `a`.`b`, an argument's key or
// value as written. Line and Col are where it starts, EndLine and EndCol
// where it ends (exclusive), all 1-based; Col counts bytes from the start of
// the line, as tangstd diagnostic.Pos does. The zero Span means unknown: a document read
// from a .geul stream or built by a program carries none.
type Span struct {
	Line    int `json:"line,omitempty"`
	Col     int `json:"col,omitempty"`
	EndLine int `json:"endLine,omitempty"`
	EndCol  int `json:"endCol,omitempty"`
}
