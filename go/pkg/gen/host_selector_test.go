//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestHostSelector — hostSelector upper-cases the first letter of alias-qualified host names
package gen

import "testing"

func TestHostSelector(t *testing.T) {
	cases := []struct{ alias, name, want string }{
		{"bank", "withdraw", "bank.Withdraw"},
		{"policy", "IsIPBlocked", "policy.IsIPBlocked"},
		{"nlp", "score", "nlp.Score"},
		{"기록", "이체완료", "기록.이체완료"},
		{"x", "", "x."},
		{"error", "response", "errorpkg.Response"},
	}
	for _, c := range cases {
		if got := hostSelector(c.alias, c.name); got != c.want {
			t.Errorf("hostSelector(%q, %q) = %q, want %q", c.alias, c.name, got, c.want)
		}
	}
}
