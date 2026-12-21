//ff:type feature=tangdown type=model
//ff:what Endpoint — a tangdown:Provides entry (external entry point)
package ast

// Endpoint is a single "provides `name`" entry: an external entry point. Its
// body runs top to bottom; Execs holds its do statements in source order (the
// interleaving with Requires/Runs/Checks is carried by Line and by the
// document's block order).
type Endpoint struct {
	Name     string    `json:"name"`
	Requires []Require `json:"requires,omitempty"`
	Runs     []string  `json:"runs,omitempty"`   // Run-mode case names
	Checks   []string  `json:"checks,omitempty"` // Evaluate-mode case names
	Execs    []Exec    `json:"execs,omitempty"`  // do statements, in source order
	Line     int       `json:"line"`
	Col      int       `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine  int       `json:"endLine,omitempty"` // line where the statement ends
	EndCol   int       `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	NameSpan Span      `json:"nameSpan,omitzero"`
}
