//ff:type feature=tangdown type=parser
//ff:what posErrorKo — a KO parse diagnostic carrying its file path and 1-based line
package ko

// posErrorKo is one KO parse diagnostic. Error() renders "path:line: message"
// exactly as before; the separate Line lets Encode sort collected diagnostics
// into source order.
type posErrorKo struct {
	Path string
	Line int
	Code string
	Msg  string
}
