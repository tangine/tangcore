//ff:type feature=tangdown type=model pattern=error-collection
//ff:what List — several diagnostics reported together; as an error it prints one per line
package diag

// List is the diagnostics of one run, in report order. It implements error
// (one Diagnostic.Error per line), so parser and validator functions that
// return error can return a List and callers recover it with errors.As or
// FromError.
type List []Diagnostic
