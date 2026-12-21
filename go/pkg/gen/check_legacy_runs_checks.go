//ff:func feature=tangdown type=codegen control=sequence
//ff:what checkLegacyRunsChecks — reject a provides/internal body carrying the legacy run/check lists
package gen

import "fmt"

// checkLegacyRunsChecks returns an error when a provides or internal body
// carries the legacy Runs/Checks lists. The parsers no longer produce them (a
// case is judged by naming it in a do statement's condition); only an AST
// built another way (e.g. decoded from an older .geul stream) can hold them,
// and gen stops explicitly instead of dropping them. owner and line name the
// body in the message.
func checkLegacyRunsChecks(owner string, line int, runs, checks []string) error {
	if len(runs) == 0 && len(checks) == 0 {
		return nil
	}
	return fmt.Errorf("gen: %s line %d: run/check statements are not generated (name the case in a do statement's condition)", owner, line)
}
