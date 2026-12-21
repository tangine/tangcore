//ff:type feature=tangdown type=model
//ff:what patKindsKo — the token-kind letters of the KO pattern notation
package ko

// patKindsKo maps the token-kind letters of the pattern notation
// (compilePatternKo) to their element: N a single backtick name, R a function
// reference (`f` or `a`.`f`), B a {…} block, L a […] list, C a 맥락[…] ctx
// reference, S a "…" string, D a number, P a percent, W any bare word, ","
// a comma, and A any one token (Kind -1).
var patKindsKo = map[string]patKo{
	"N": {Op: 'k', Kind: tkNameKo, MaxParts: 1},
	"R": {Op: 'k', Kind: tkNameKo, MaxParts: 2},
	"B": {Op: 'k', Kind: tkBlockKo},
	"L": {Op: 'k', Kind: tkListKo},
	"C": {Op: 'k', Kind: tkCtxKo},
	"S": {Op: 'k', Kind: tkStringKo},
	"D": {Op: 'k', Kind: tkNumberKo},
	"P": {Op: 'k', Kind: tkPercentKo},
	"W": {Op: 'k', Kind: tkWordKo},
	",": {Op: 'k', Kind: tkCommaKo},
	"A": {Op: 'k', Kind: -1},
}
