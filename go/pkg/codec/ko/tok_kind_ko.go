//ff:type feature=tangdown type=model
//ff:what tokKindKo — kind of a KO delimiter-unit token (word, name chain, block, list, ctx ref, string, number, percent, comma)
package ko

// tokKindKo classifies one delimiter unit of a KO statement (tokenizeKo).
// Everything a TANGEUL statement carries is delimited — names by backticks,
// arguments by {…}, lists by […], ctx references by 맥락[…], strings by "…" —
// so what remains between the units is a bare word: a keyword or a particle.
type tokKindKo int

const (
	// tkWordKo is a bare word: a keyword, a particle, or an unquoted literal.
	tkWordKo tokKindKo = iota
	// tkNameKo is a backtick name or a dot-joined chain of them (`a`.`b`).
	tkNameKo
	// tkBlockKo is a {…} block (JSON strings inside respected).
	tkBlockKo
	// tkListKo is a […] list.
	tkListKo
	// tkCtxKo is a ctx reference 맥락["a"]["b"].
	tkCtxKo
	// tkStringKo is a "…" JSON string (quotes kept in Text).
	tkStringKo
	// tkNumberKo is a number (650, 0.5, -1.5e3).
	tkNumberKo
	// tkPercentKo is an integer percent (75%); Text is the digits.
	tkPercentKo
	// tkCommaKo is a comma.
	tkCommaKo
)
