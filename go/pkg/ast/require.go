//ff:type feature=tangdown type=model
//ff:what Require — a required context field declaration (`<field> is required`)
package ast

// Require is a `field` is required [as Type] declaration.
type Require struct {
	Field     string `json:"field"`
	Type      string `json:"type,omitempty"`
	Line      int    `json:"line"`
	Col       int    `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine   int    `json:"endLine,omitempty"` // line where the statement ends
	EndCol    int    `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	FieldSpan Span   `json:"fieldSpan,omitzero"`
}
