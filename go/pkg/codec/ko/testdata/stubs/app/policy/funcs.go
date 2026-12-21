// Package policy stands in for the host package app/policy that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package policy

var Funcs = map[string]any{
	"After":       nil,
	"Audit":       nil,
	"Boot":        nil,
	"Deny":        nil,
	"Drop":        nil,
	"Elevate":     nil,
	"Grant":       nil,
	"IsIPBlocked": nil,
	"IsInternal":  nil,
	"Lacks":       nil,
	"Load":        nil,
	"P1":          nil,
	"P2":          nil,
	"P3":          nil,
	"Press":       nil,
	"Serve":       nil,
	"Tick":        nil,
}
