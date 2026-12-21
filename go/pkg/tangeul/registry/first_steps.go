//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what firstSteps — for each context key, the first body step (1-based) that writes it and the first that requires it
package registry

// firstSteps returns, for the steps of a body, the number (1-based, as the
// body is numbered) of the first do statement writing each top-level context
// key (its output block; 맥락["k"]["s"] writes "k") and of the first
// `required` line of each field. A do writes whether or not its condition
// holds: the check is about order, not about which branch runs.
func firstSteps(steps []bodyStep) (writes, requires map[string]int) {
	writes, requires = make(map[string]int), make(map[string]int)
	for i, s := range steps {
		if s.Require != nil {
			if _, ok := requires[s.Require.Field]; !ok {
				requires[s.Require.Field] = i + 1
			}
			continue
		}
		for _, o := range s.Exec.Outputs {
			if _, ok := writes[o.Key]; !ok {
				writes[o.Key] = i + 1
			}
		}
	}
	return writes, requires
}
