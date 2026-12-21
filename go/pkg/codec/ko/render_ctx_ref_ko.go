//ff:func feature=tangdown type=parser control=sequence
//ff:what renderCtxRefKo — render a ctx reference as 맥락["키"] or 맥락["키"]["키"]
package ko

import (
	"fmt"
	"strings"
)

// renderCtxRefKo renders a ctx reference: 맥락["key"], plus ["sub"] when sub is
// set. An empty key or a key holding '"' has no surface form and is an error.
// It inverts parseCtxRefKo.
func renderCtxRefKo(key, sub string) (string, error) {
	if key == "" || strings.Contains(key+sub, "\"") {
		return "", fmt.Errorf("ko: ctx key %q/%q has no surface form (empty or holding a double quote)", key, sub)
	}
	s := "맥락[\"" + key + "\"]"
	if sub != "" {
		s += "[\"" + sub + "\"]"
	}
	return s, nil
}
