//ff:func feature=tangdown type=parser control=selection
//ff:what opensClauseKo — report whether the tokens left after a statement start a clause or an element (a comma, a name, a block, a list, a keyword or a particle)
package ko

// opensClauseKo reports whether rest, the tokens left after a complete
// statement, start a clause or an element of that statement: a comma, a
// backtick name, a {…} block, a […] list, a KO keyword (koKeywords) or an
// ignored particle (koParticles). Such a rest is a broken or misplaced part of
// the statement (TGP-014), not text left over (TGP-015) — as the EN parser's
// opensClause.
func opensClauseKo(rest []tokKo) bool {
	switch rest[0].Kind {
	case tkCommaKo, tkNameKo, tkBlockKo, tkListKo:
		return true
	case tkWordKo:
		return koKeywords[rest[0].Text] || koParticles[rest[0].Text]
	default:
		return false
	}
}
