//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestBuildCaseRuns — endpoint and internal runs route by owner; an undeclared owner errors
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestBuildCaseRuns appends a run to an endpoint and to an internal trigger and
// rejects each prop with an owner the stream never declared.
func TestBuildCaseRuns(t *testing.T) {
	rows := []struct {
		name    string
		prop    tangine.PropCode
		src     tangine.TID
		wantErr bool
	}{
		{"endpoint run", tangine.PropRuns, 1, false},
		{"internal run", tangine.PropTriggers, 3, false},
		{"unknown endpoint", tangine.PropRuns, 9, true},
		{"unknown trigger", tangine.PropTriggers, 9, true},
	}
	for _, r := range rows {
		d := newDec(testWire)
		d.epByTID[1], d.trByTID[3] = 0, 0
		d.ast.Provides = []ast.Endpoint{{}}
		d.ast.Internals = []ast.Internal{{}}
		d.nodeName[2] = "c"
		_, err := buildCaseRuns(d, tangine.EdgePacket{Prop: r.prop, Src: r.src, DstTID: 2})
		if (err != nil) != r.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", r.name, err, r.wantErr)
		}
		if !r.wantErr && len(d.ast.Provides[0].Runs)+len(d.ast.Internals[0].Runs) != 1 {
			t.Errorf("%s: runs not appended", r.name)
		}
	}
}
