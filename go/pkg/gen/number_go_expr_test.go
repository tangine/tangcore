//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestNumberGoExpr — integers become int64(n), other numbers float64(f), out-of-range ones are errors
package gen

import "testing"

// TestNumberGoExpr checks numberGoExpr: an integer (negative too) becomes
// int64(n) and must fit int64, a decimal or exponent number becomes float64(f)
// in Go's canonical form and must be finite, and a text that is not a number is
// an error.
func TestNumberGoExpr(t *testing.T) {
	ok := map[string]string{
		"0": "int64(0)", "-1": "int64(-1)", "9223372036854775807": "int64(9223372036854775807)",
		"0.5": "float64(0.5)", "-1.5e3": "float64(-1500)", "1E-2": "float64(0.01)", "2e0": "float64(2)",
	}
	for in, want := range ok {
		if got, err := numberGoExpr(in); err != nil || got != want {
			t.Errorf("numberGoExpr(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	bad := map[string]string{
		"9223372036854775808": "number 9223372036854775808 does not fit int64",
		"x":                   "number x does not fit int64",
		"1e400":               "number 1e400 is not a finite float64",
		"1.x":                 "number 1.x is not a finite float64",
	}
	for in, want := range bad {
		if _, err := numberGoExpr(in); err == nil || err.Error() != want {
			t.Errorf("numberGoExpr(%q) error = %v; want %s", in, err, want)
		}
	}
}
