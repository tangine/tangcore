// Package auth stands in for the host package app/auth that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package auth

var Funcs = map[string]any{
	"IsLocked":       nil,
	"VerifyPassword": nil,
}
