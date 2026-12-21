//ff:type feature=tangdown type=model
//ff:what Role — case node role (general/counter/except rule)
package ast

// Role classifies a Node's engine role.
type Role int

const (
	// GeneralRule maps to a tangine Rule (Warrant).
	GeneralRule Role = iota
	// CounterRule maps to a tangine Counter (Rebuttal).
	CounterRule
	// ExceptRule maps to a tangine Except (Defeater).
	ExceptRule
)
