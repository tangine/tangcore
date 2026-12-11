//ff:func feature=custom type=test control=iteration dimension=1
//ff:what checkCode — TS[PVL]-NNN 꼴과 글자↔수준 일치만 받는다(다른 SSOT 코드, 교차 코드, 틀린 수준은 거절)
package custom

import "testing"

func TestCheckCode(t *testing.T) {
	cases := []struct {
		code  string
		level Level
		ok    bool
	}{
		{"TSP-001", LevelCheck, true},
		{"TSV-013", LevelCheck, true},
		{"TSL-001", LevelLint, true},
		{"TSL-001", LevelCheck, false},
		{"TSV-001", LevelLint, false},
		{"TGV-001", LevelCheck, false},
		{"FTP-001", LevelCheck, false},
		{"TSC-001", LevelCheck, false},
		{"TSV-01", LevelCheck, false},
		{"TSOAV-001", LevelCheck, false},
	}
	for _, c := range cases {
		if err := checkCode(c.code, c.level); (err == nil) != c.ok {
			t.Errorf("checkCode(%q, %s) = %v, want ok %v", c.code, c.level, err, c.ok)
		}
	}
}
