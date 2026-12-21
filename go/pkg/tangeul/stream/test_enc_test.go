//ff:func feature=tangdown type=util control=sequence
//ff:what testEnc — test helper: a Writer state over tt at the narrow test widths
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// testEnc returns a Writer state over tt (an empty table when nil) at testWire,
// issuing non-primary Edge Ids from tt.primaryEnd (or 1).
func testEnc(tt *tidTable) *enc {
	if tt == nil {
		tt = &tidTable{byRef: map[string]tangine.TID{}, aliasByName: map[string]tangine.TID{}, caseByName: map[string]tangine.TID{}, nodeByCase: map[string]tangine.TID{}, primaryEnd: 1}
	}
	return &enc{tt: tt, wire: testWire, next: tt.primaryEnd}
}
