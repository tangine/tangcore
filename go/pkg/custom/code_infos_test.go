//ff:func feature=custom type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml이 생성물(codes_gen.go)과 같고, 코드가 TS 규격·수준·순서·번호 연속을 지키며 살아 있는 코드는 fix가, 은퇴 코드는 상수 이름 없이 Retired: 설명이 있고, 패키지가 살아 있는 코드를 모두 쓴다
package custom

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(diagnostic.GenerateCodes("custom", infos)) != string(gen) {
		t.Fatalf("codes_gen.go is stale (regenerate with diagnostic.GenerateCodes): %v", err)
	}
	for _, e := range diagnostic.CheckCodeUse(infos, ".") {
		t.Error(e)
	}
	retired := []string{"TSV-004", "TSV-005"}
	order, next := "", map[string]int{}
	for _, c := range infos {
		head := c.Code[:3]
		next[head]++
		order += head + " "
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || c.Code[:2] != "TS" || c.Code != fmt.Sprintf("%s-%03d", head, next[head]) {
			t.Errorf("code %s: err %v, want number %03d", c.Code, err, next[head])
		}
		if c.Retired != slices.Contains(retired, c.Code) || !c.Retired && c.Fix == "" || c.Retired && (c.Name != "" || !strings.HasPrefix(c.Explain, "Retired: ")) {
			t.Errorf("code %s: retired %v, name %q, fix %q, explain %q", c.Code, c.Retired, c.Name, c.Fix, c.Explain)
		}
	}
	if len(infos) != 27 || strings.Contains(order, "TSV TSP") {
		t.Errorf("%d codes (want 27), order %s", len(infos), order)
	}
}
