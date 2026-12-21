//ff:type feature=tangdown type=model
//ff:what caseBodyKeywords, bodyKeywords — the EN form keywords of a case body and of a provides/internal body
package parser

// caseBodyKeywords are the words that mark an EN case-body statement form —
// node (rule), require (required), attack (don't, attacks), supersede
// (supersedes, supersede in order) and the execution forms a case rejects
// (do, run, check, undo). bodyKeywords mark a provides or internal body
// statement: require and the execution forms. An item without one of them is
// no statement of its body (TGP-013, trailOrMiss), the counterpart of the KO
// sentence-final keywords.
var (
	caseBodyKeywords = []string{"rule", "required", "don't", "attacks", "supports", "supersedes", "supersede", "do", "run", "check", "undo"}
	bodyKeywords     = []string{"required", "do", "run", "check", "undo"}
)
