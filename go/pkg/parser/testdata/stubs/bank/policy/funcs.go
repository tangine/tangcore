// Package policy stands in for the host package bank/policy that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package policy

var Funcs = map[string]any{
	"Allow":        nil,
	"Deny":         nil,
	"HasLicense":   nil,
	"IsIPBlocked":  nil,
	"IsInternalIP": nil,
	"IsOverdrawn":  nil,
	"IsPending":    nil,
}
