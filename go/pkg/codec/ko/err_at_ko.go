//ff:func feature=tangdown type=parser control=sequence
//ff:what errAtKo — build a coded "path:line: message" positioned error for KO parsers
package ko

import "fmt"

// errAtKo formats a KO parser error consistently as "path:line: message",
// mirroring parser.errAt so KO and EN diagnostics read the same, and carries
// its diagnostic code (a diag.Code* TGP constant, the same code the EN parser
// reports for the same problem). The result is a *posErrorKo so Encode can
// sort collected diagnostics by line and turn them into a diag.List.
func errAtKo(path string, line int, code, format string, args ...any) error {
	return &posErrorKo{Path: path, Line: line, Code: code, Msg: fmt.Sprintf(format, args...)}
}
