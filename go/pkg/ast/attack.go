//ff:type feature=tango type=model
//ff:what Attack — a defeat edge (`don't <target> when <attacker>` / `<attacker> attacks <target> with force F`)
package ast

// Attack stores a directed attack or support from Attacker to Target.
// `do not` is equivalent to `don't`. Force is nil for the omitted form
// (`don't X when Y`, force 1, GEUL F_FORCE off) and non-nil for the explicit
// form (`Y attacks X with force F`, F in [0, 1], F_FORCE on — even for 1.0).
type Attack struct {
	Percent      bool     `json:"percent,omitempty"`
	Floor        *float64 `json:"floor,omitempty"`
	Ceiling      *float64 `json:"ceiling,omitempty"`
	Growth       *float64 `json:"growth,omitempty"`
	Decay        *float64 `json:"decay,omitempty"`
	Recovery     *float64 `json:"recovery,omitempty"`
	Support      bool     `json:"support,omitempty"` // true for Supports instead of Attacks
	Target       string   `json:"target"`
	Attacker     string   `json:"attacker"`
	Force        *float64 `json:"force,omitempty"`
	Line         int      `json:"line"`
	Col          int      `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine      int      `json:"endLine,omitempty"` // line where the statement ends
	EndCol       int      `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	TargetSpan   Span     `json:"targetSpan,omitzero"`
	AttackerSpan Span     `json:"attackerSpan,omitzero"`
}
