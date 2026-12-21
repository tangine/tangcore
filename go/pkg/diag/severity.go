//ff:type feature=tangdown type=model
//ff:what Severity — how serious a diagnostic is: error (stops encode/check/gen) or warning (advisory)
package diag

// Severity says how serious a Diagnostic is. An Error rejects the document
// (parse, encode, check and gen stop); a Warning is advisory and never does.
type Severity string

const (
	// Error rejects the document.
	Error Severity = "error"
	// Warning is advisory: the document is still accepted.
	Warning Severity = "warning"
)
