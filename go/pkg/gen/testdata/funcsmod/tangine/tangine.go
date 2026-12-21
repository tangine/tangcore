// Package tangine stands in for the tangine types a Funcs registry uses. It
// declares no Funcs itself, so it is also the "package without Funcs" fixture.
package tangine

// Context is the evaluation context.
type Context interface{}

// Backing holds a call's arguments.
type Backing map[string]any

// FuncEntry is one registered function.
type FuncEntry struct {
	Fn    any
	Usage string
}

// Registry lists a package's callable functions.
type Registry map[string]FuncEntry
