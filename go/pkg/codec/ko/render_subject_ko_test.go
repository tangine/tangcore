//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderSubjectKo — renderSubjectKo emits `이 문서는 `p` 의 `d` 이다`
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestRenderSubjectKo checks the subject declaration form.
func TestRenderSubjectKo(t *testing.T) {
	if got := renderSubjectKo(doc.Subject{Package: "coffee", Name: "아메리카노"}); got != "이 문서는 `coffee` 의 `아메리카노` 이다" {
		t.Errorf("renderSubjectKo = %q", got)
	}
}
