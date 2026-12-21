//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestAppendNode — a valid Node appends its words to body; an unencodable Node records an error and leaves body untouched
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
)

// TestAppendNode covers both branches of appendNode: EncodeNode succeeding (the
// words are appended to *body) and EncodeNode failing because F_FUNC is set but
// Func is nil (the error propagates and body is left untouched).
func TestAppendNode(t *testing.T) {
	cases := []struct {
		name    string
		p       tangine.NodePacket
		wantErr bool
	}{
		{"valid node", tangine.NodePacket{Type: tangine.NodeRule, Span: tangine.Span{}}, false},
		{"F_FUNC set without Func errors", tangine.NodePacket{Flags: tangine.NodeFlagFunc}, true},
	}

	run := func(t *testing.T, i int) {
		c := cases[i]
		var body []core.Word
		e := testEnc(nil)
		appendNode(e, &body, c.p)
		if c.wantErr {
			if e.err == nil {
				t.Fatalf("want error, got nil")
			}
			if len(body) != 0 {
				t.Errorf("body should stay empty on error, got %v", body)
			}
			return
		}
		if e.err != nil {
			t.Fatalf("appendNode: %v", e.err)
		}
		want, err := tangine.EncodeNode(c.p, testWire)
		if err != nil {
			t.Fatalf("EncodeNode reference: %v", err)
		}
		if len(body) != len(want) {
			t.Errorf("body = %v, want %v", body, want)
		}
	}

	for i := range cases {
		t.Run(cases[i].name, func(t *testing.T) { run(t, i) })
	}
}
