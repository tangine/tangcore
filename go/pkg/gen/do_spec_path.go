//ff:func feature=tangdown type=codegen control=sequence
//ff:what doSpecPath — the Go []string literal of a 1- or 2-step ctx path
package gen

import "strconv"

// doSpecPath renders the ctx path of a do input or output as a Go []string
// literal: []string{"key"} for a top-level key, []string{"key", "sub"} when sub
// (the second-level key) is set.
func doSpecPath(key, sub string) string {
	if sub == "" {
		return "[]string{" + strconv.Quote(key) + "}"
	}
	return "[]string{" + strconv.Quote(key) + ", " + strconv.Quote(sub) + "}"
}
