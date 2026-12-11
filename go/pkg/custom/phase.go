//ff:type feature=custom type=model
//ff:what Phase — 진단을 낸 단계(parse, validate)
package custom

// Phase identifies which stage produced the diagnostic.
type Phase string

// Diagnostic phases.
const (
	PhaseParse    Phase = "parse"
	PhaseValidate Phase = "validate"
)
