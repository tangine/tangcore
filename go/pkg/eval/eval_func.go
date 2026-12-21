//ff:type feature=tangdown type=engine
//ff:what evalFunc — a compiled rule closure evaluating to (verdict, evidence)
package eval

// evalFunc is a compiled rule closure: given a runtime scope it returns the
// verdict in [−1, 1] and the evidence the host rule function reported.
type evalFunc func(sc *scope) (float64, any)
