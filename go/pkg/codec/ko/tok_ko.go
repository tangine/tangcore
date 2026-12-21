//ff:type feature=tangdown type=model
//ff:what tokKo — one delimiter-unit token of a KO statement
package ko

// tokKo is one delimiter unit of a KO statement (tokenizeKo). Text is the
// token's source text (a percent keeps only its digits); Parts holds the
// backtick-stripped names of a tkNameKo chain (`a`.`b` → ["a", "b"]). Off
// and End are the token's byte span in the tokenized text, so a run of tokens
// can be read back verbatim.
type tokKo struct {
	Kind  tokKindKo
	Text  string
	Parts []string
	Off   int
	End   int
}
