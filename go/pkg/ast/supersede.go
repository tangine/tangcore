//ff:type feature=tangdown type=model
//ff:what Supersede — a supersede edge ("`x` supersedes `y`")
package ast

// Supersede is a supersede edge: superseder.Supersedes(superseded).
// Unlike Attack it crisply excludes the target from the tally rather than
// lowering its verdict.
type Supersede struct {
	Superseder     string   `json:"superseder"`
	Superseded     string   `json:"superseded"`
	Chain          []string `json:"chain,omitempty"` // source sugar, present on the chain's first expanded edge only
	Line           int      `json:"line"`
	Col            int      `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine        int      `json:"endLine,omitempty"` // line where the statement ends
	EndCol         int      `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	SupersederSpan Span     `json:"supersederSpan,omitzero"`
	SupersededSpan Span     `json:"supersededSpan,omitzero"`
}
