// Package dynamic builds its Funcs at run time, which CheckFuncs cannot read.
package dynamic

var Funcs = build()

func build() map[string]int { return nil }
