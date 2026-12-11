//ff:func feature=custom type=test control=iteration dimension=1
//ff:what parseCodes — 모르는 키·잘못된 코드·중복 코드·중복 이름·빈 요약을 거절하고, 수준과 기본 이름을 채운다
package custom

import "testing"

func TestParseCodes(t *testing.T) {
	infos, err := parseCodes([]byte("- code: TSL-001\n  summary: s\n- code: TSV-001\n  retired: true\n"))
	if err != nil || infos[0].Level != LevelLint || infos[0].Name != "CodeTSL001" || infos[1].Name != "" || infos[1].Level != LevelCheck {
		t.Fatalf("parseCodes = %+v, %v", infos, err)
	}
	for _, bad := range []string{
		"- code: TSV-001\n  summary: s\n  other: x\n",
		"- code: TGV-001\n  summary: s\n",
		"- code: TSV-001\n  summary: s\n- code: TSV-001\n  summary: t\n",
		"- code: TSV-001\n  name: X\n  summary: s\n- code: TSV-002\n  name: X\n  summary: t\n",
		"- code: TSV-001\n  name: x\n  summary: s\n",
		"- code: TSV-001\n",
		"- code: TSV-001\n  summary: \"a\\nb\"\n",
	} {
		if _, err := parseCodes([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
