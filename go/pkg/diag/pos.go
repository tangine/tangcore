//ff:type feature=tangdown type=model
//ff:what Pos — a 1-based line and byte column in a TANGEUL source (0 = unknown)
package diag

// Pos is a position in a TANGEUL source. Line and Col are 1-based; 0 means
// unknown (a whole-document problem has Line 0, a line-only one Col 0). Col
// counts bytes from the start of the line, as go/token does.
type Pos struct {
	Line int `json:"line"`
	Col  int `json:"col,omitempty"`
}
