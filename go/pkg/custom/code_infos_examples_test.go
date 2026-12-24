//ff:func feature=custom type=test control=iteration dimension=1
//ff:what CodeInfos 예시 — 파일 트리로 쓴 예시마다 bad는 specs/internal 아래(go.mod가 있으면 모듈 트리)에서 그 코드를 내고 good은 진단이 없다(글로 쓴 예시는 TSP-001 하나뿐, 은퇴 코드는 예시 없음)
package custom

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfosExamples(t *testing.T) {
	var prose, retired []string
	for _, c := range CodeInfos() {
		bad, good := treeFiles(c.Example.Bad), treeFiles(c.Example.Good)
		if c.Retired {
			retired = append(retired, c.Code+c.Example.Bad+c.Example.Good)
			continue
		}
		if bad == nil || good == nil {
			prose = append(prose, c.Code)
			continue
		}
		_, diags := ParseDir(writeExample(t, bad))
		if !slices.ContainsFunc(diags, func(d diagnostic.Diagnostic) bool { return d.Code == c.Code }) {
			t.Errorf("%s: bad example gives %v", c.Code, diags)
		}
		if _, diags := ParseDir(writeExample(t, good)); len(diags) != 0 {
			t.Errorf("%s: good example gives %v", c.Code, diags)
		}
	}
	if !slices.Equal(retired, []string{"TSV-004", "TSV-005"}) {
		t.Errorf("retired codes (with their examples): %v", retired)
	}
	if !slices.Equal(prose, []string{CodeRead}) {
		t.Errorf("examples not written as file trees: %v", prose)
	}
}
