//ff:type feature=tangdown type=model
//ff:what Level — a node's crisp reporting level (unset/fail/review)
package ast

// Level classifies a Node's crisp reporting level for reins-style
// aggregation. It aligns numerically and semantically with tangine.Level
// but is a distinct tool-chain type; the ast package never imports tangine.
type Level int

const (
	// LevelUnset is the zero value: no explicit level was written.
	LevelUnset Level = iota
	// LevelFail maps to tangine.Fail at codegen time.
	LevelFail
	// LevelReview maps to tangine.Review at codegen time.
	LevelReview
)
