//ff:type feature=tangdown type=model
//ff:what Diagnostic — one coded problem (code, severity, start/end position, message) found in a TANGEUL document
package diag

// Diagnostic is one problem the parsers, the validator or the linter found in
// a TANGEUL document. Code is the rule ID — TGP-NNN (parse), TGV-NNN
// (validate) or TGL-NNN (lint), listed in DIAGNOSTICS.ko.md. Message says what
// is wrong and does not repeat Code. Pos is where the problem starts and End
// where it ends (End is exclusive; both may be zero when unknown). Path is
// the document path as given to the parser.
type Diagnostic struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Path     string   `json:"path,omitempty"`
	Pos      Pos      `json:"pos"`
	End      Pos      `json:"end"`
	Message  string   `json:"message"`
}
