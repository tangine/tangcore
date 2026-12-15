//ff:func feature=tango type=util control=sequence
//ff:what TestInternalLabel — an internal body is named by its event or its interval
package registry

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestInternalLabel(t *testing.T) {
	if got := internalLabel(ast.Internal{Kind: ast.OnEvent, Event: "job.done"}); got != "internal on job.done" {
		t.Errorf("event: %q", got)
	}
	if got := internalLabel(ast.Internal{Kind: ast.EveryTick, Interval: "30s"}); got != "internal every 30s" {
		t.Errorf("tick: %q", got)
	}
}
