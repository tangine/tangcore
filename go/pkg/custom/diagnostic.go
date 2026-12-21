//ff:type feature=custom type=model
//ff:what Diagnostic — 검사기가 내는 진단 하나(위치·단계·수준·코드·문구·조언·근거). yongol pkg/diagnostic 규격과 같은 꼴
package custom

// Diagnostic reports one problem in the checked Go code. The checker
// collects them in a []Diagnostic and keeps going instead of stopping at
// the first error.
//
// The shape is the one of yongol pkg/diagnostic (yongol depends on tangdown,
// so tangdown cannot import it): Code is the rule ID TS<P|V|L>-<three digits>
// (see checkCode), its constants generated from codes.yaml; Message says
// what is wrong and does not repeat Code; Level check is an error, lint is
// advice. Phase, Advice and Basis are filled when known: Phase follows the
// kind letter, Advice and Basis stay empty in the rules of this package.
//
// It is not tangdown pkg/diag (TANGDOWN document diagnostics, TG codes, error
// and warning severities): the two sets of codes and their tooling stay
// apart.
type Diagnostic struct {
	Pos
	Phase   Phase  // parse (TSP) or validate (TSV, TSL)
	Level   Level  // check or lint, from the kind letter of Code
	Code    string // rule ID, e.g. TSP-002, TSV-011
	Message string // what is wrong
	Advice  string // how to fix it; empty when not given
	Basis   []string
}
