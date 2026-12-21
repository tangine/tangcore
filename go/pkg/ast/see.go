//ff:type feature=tangdown type=model
//ff:what See — a `see ... from ...` package reference declaration
package ast

// See declares a package reference: see `alias` from `package_path`.
type See struct {
	Alias       string `json:"alias"`
	Package     string `json:"package"`
	Line        int    `json:"line"`
	Col         int    `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine     int    `json:"endLine,omitempty"` // line where the statement ends
	EndCol      int    `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	AliasSpan   Span   `json:"aliasSpan,omitzero"`
	PackageSpan Span   `json:"packageSpan,omitzero"`
}
