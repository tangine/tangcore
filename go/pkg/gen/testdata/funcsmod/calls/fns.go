package calls

import "example.com/funcsmod/toulmin"

type helper struct{}

// Allow is a method named like a registered function; fnKind skips it.
func (helper) Allow() {}

// Respond is a do.
func Respond(ctx toulmin.Context, backing toulmin.Backing) error { return nil }

// Allow is a rule.
func Allow(toulmin.Context, toulmin.Backing) (float64, any) { return 1, nil }

// Gate is a bool rule.
func Gate(_ toulmin.Context, _ toulmin.Backing) (bool, interface{}) { return true, nil }

// Echo is a do taking any input names (Usage in: wildcard "*").
func Echo(ctx toulmin.Context, backing toulmin.Backing) error { return nil }

// Bad matches neither form.
func Bad(x, y int) error { return nil }
