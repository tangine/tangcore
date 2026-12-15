//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderSubject — renderSubject emits `this document is `d` of `p``
package en

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestRenderSubject checks the subject declaration form.
func TestRenderSubject(t *testing.T) {
	if got := renderSubject(doc.Subject{Package: "coffee", Name: "americano"}); got != "this document is `americano` of `coffee`" {
		t.Errorf("renderSubject = %q", got)
	}
}
