//ff:type feature=tangdown type=model
//ff:what patKo — a compiled node of a KO sentence-form pattern (compilePatternKo)
package ko

// patKo is one node of a compiled sentence-form pattern (compilePatternKo).
// Op is 'k' (one token of Kind; MaxParts > 0 bounds a name chain's length),
// 'w' (a keyword or particle slot: one of the Words alternatives, each a run
// of one or more bare words), 's' (sequence of Subs), 'a' (alternatives in
// Subs, tried in order), '?' (optional Subs[0], tried first) or '*' (zero or
// more Subs[0], greedy). Cap names the capture an element records.
type patKo struct {
	Op       byte
	Kind     tokKindKo
	MaxParts int
	Words    [][]string
	Cap      string
	Subs     []*patKo
}
