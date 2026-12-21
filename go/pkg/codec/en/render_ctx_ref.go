//ff:func feature=tangdown type=parser control=sequence
//ff:what renderCtxRef — render a ctx reference as ctx["key"] or ctx["key"]["sub"]
package en

import (
	"fmt"
	"strings"
)

// renderCtxRef renders a ctx reference: ctx["key"], plus ["sub"] when sub is
// set. An empty key or a key holding '"' has no surface form and is an error.
// It inverts parser.parseCtxRef.
func renderCtxRef(key, sub string) (string, error) {
	if key == "" || strings.Contains(key+sub, "\"") {
		return "", fmt.Errorf("en: ctx key %q/%q has no surface form (empty or holding a double quote)", key, sub)
	}
	s := "ctx[\"" + key + "\"]"
	if sub != "" {
		s += "[\"" + sub + "\"]"
	}
	return s, nil
}
