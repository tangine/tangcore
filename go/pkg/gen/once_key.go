//ff:func feature=tangdown type=codegen control=sequence
//ff:what onceKey — builds the codegen once-guard key convention
package gen

import "fmt"

// onceKey builds the codegen once-guard key convention
// "once:<subject>.<owner>#<n>": owner is the endpoint name (a provides body)
// or the generated function name (an internal body), n the 0-based index of
// the do statement among the body's do statements.
func onceKey(subject, owner string, n int) string {
	return fmt.Sprintf("once:%s.%s#%d", subject, owner, n)
}
