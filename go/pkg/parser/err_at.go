//ff:func feature=tangdown type=parser control=sequence
//ff:what errAt — build a coded "path:line: message" parser diagnostic
package parser

import "fmt"

// errAt formats a parser diagnostic consistently as "path:line: message" with
// its diagnostic code (a diag.Code* TGP constant). The result is a *lineError
// so collected errors can be sorted by line and turned into a diag.List.
func errAt(path string, line int, code, format string, args ...any) error {
	return &lineError{Path: path, Line: line, Code: code, Msg: fmt.Sprintf(format, args...)}
}
