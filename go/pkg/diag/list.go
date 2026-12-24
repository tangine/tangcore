//ff:type feature=tangdown type=model pattern=error-collection
//ff:what List — several diagnostics reported together; as an error it prints one per line
package diag

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// List is the diagnostics of one run, in report order: tangstd
// diagnostic.Diagnostic with the TANGDOWN codes of this package (TGP-NNN
// parse, TGV-NNN validate, TGL-NNN lint, listed in DIAGNOSTICS.ko.md). An
// error is LevelCheck and rejects the document; a warning is LevelLint and
// never does. It implements error (one "path:line: message" line per
// diagnostic), so parser and validator functions that return error can return
// a List — of one diagnostic too — and callers recover it with errors.As or
// FromError.
type List []diagnostic.Diagnostic
