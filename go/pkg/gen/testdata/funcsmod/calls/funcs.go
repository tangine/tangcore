// Package calls is the CheckFuncs fixture with a readable Funcs registry.
package calls

import "example.com/funcsmod/toulmin"

// Funcs lists the functions TANGO may call from this package.
var Funcs = toulmin.Registry{
	"Respond": {Fn: Respond, Usage: `
in:
  code: int64
  message: string
out:
  id: string
`},
	"Allow": {Fn: Allow, Usage: "in:\n" + "  user-id: int64\n"},
	"Gate":  {Fn: Gate},
	"Bad":   {Fn: Bad, Usage: "in:\n  a: int64\n"},
	"Loose": {Fn: loose, Usage: "in: {}"},
	"Echo": {Fn: Echo, Usage: `
in:
  "*": any
out:
  id: string
`},
}

var loose = Respond
