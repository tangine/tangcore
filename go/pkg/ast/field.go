//ff:type feature=tangdown type=model
//ff:what Field — a struct definition field (`has `f` as Type`)
package ast

// Field is a single field of a struct Definition.
type Field struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Line     int    `json:"line"`
	Col      int    `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine  int    `json:"endLine,omitempty"` // line where the statement ends
	EndCol   int    `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	NameSpan Span   `json:"nameSpan,omitzero"`
}
