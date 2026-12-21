//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestInternalFuncName — tick names from the document name plus the first do statement's condition case or "tick", on names from the document name plus the event or the index alone
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestInternalFuncName(t *testing.T) {
	cases := []struct {
		subject string
		in      ast.Internal
		want    string
	}{
		{"cafe", ast.Internal{Kind: ast.EveryTick, Execs: []ast.Exec{{Node: "can serve"}, {Node: "x"}}}, "tickCafeCanServe2"},
		{"cafe", ast.Internal{Kind: ast.EveryTick, Execs: []ast.Exec{{}, {Node: "x"}}}, "tickCafeTick2"},
		{"", ast.Internal{Kind: ast.EveryTick}, "tickTick2"},
		{"", ast.Internal{Kind: ast.OnEvent, Event: "中"}, "on2"},
		{"中", ast.Internal{Kind: ast.OnEvent, Event: "sensor.press"}, "onSensorpress2"},
		{"cafe", ast.Internal{Kind: ast.OnEvent, Event: "sensor.press"}, "onCafeSensorpress2"},
	}
	for _, tc := range cases {
		if got := internalFuncName(tc.subject, tc.in, 2); got != tc.want {
			t.Errorf("internalFuncName(%q, %+v) = %q, want %q", tc.subject, tc.in, got, tc.want)
		}
	}
}
