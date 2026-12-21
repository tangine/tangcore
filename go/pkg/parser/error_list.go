//ff:type feature=tangdown type=parser pattern=error-collection
//ff:what errorList — several parser diagnostics reported together, one per line
package parser

// errorList aggregates the parser diagnostics collected from independent
// items so one run reports them all (validate's multiError shape: one
// "path:line: message" per output line, in source order).
type errorList struct {
	errs []error
}
