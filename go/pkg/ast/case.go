//ff:type feature=tango type=model
//ff:what Case — a tango:Cases entry (judgment graph + attached execution)
package ast

// Case is a single "in case of `name`" block: a judgment graph with
// nodes, defeat edges, and attached execution edges.
type Case struct {
	Retention   *float64    `json:"retention,omitempty"`
	Alpha       float64     `json:"alpha,omitempty"`
	N           float64     `json:"n,omitempty"`
	AlphaRef    *DoArg      `json:"alphaRef,omitempty"`
	NRef        *DoArg      `json:"nRef,omitempty"`
	AlphaSpan   Span        `json:"alphaSpan,omitzero"`
	NSpan       Span        `json:"nSpan,omitzero"`
	AllowCycles *Span       `json:"allowCycles,omitempty"` // location of the explicit, case-local opt-in
	Name        string      `json:"name"`
	Requires    []Require   `json:"requires,omitempty"`
	Nodes       []Node      `json:"nodes"`
	Attacks     []Attack    `json:"attacks,omitempty"`
	Supersedes  []Supersede `json:"supersedes,omitempty"`
	Execs       []Exec      `json:"execs,omitempty"` // document declaration order (deterministic execution)
	Line        int         `json:"line"`
	Col         int         `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine     int         `json:"endLine,omitempty"` // line where the statement ends
	EndCol      int         `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	NameSpan    Span        `json:"nameSpan,omitzero"`
}
