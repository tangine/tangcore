//ff:type feature=tangdown type=parser
//ff:what parseErrorCase — one table row for ParseSource error regression tests
package parser

// parseErrorCase is one ParseSource regression row: src must fail with an
// error whose text contains "t.md:<line>: " followed (anywhere on that line)
// by want. A zero line means src must parse without error.
type parseErrorCase struct {
	name string
	src  string
	line int
	want string
}
