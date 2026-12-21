//ff:type feature=tangdown type=model
//ff:what capKo — one capture recorded while matching a KO pattern
package ko

// capKo is one capture recorded while matching a pattern: the element's Cap
// name and the token it matched (the first token of a multi-word keyword).
type capKo struct {
	Name string
	Tok  tokKo
}
