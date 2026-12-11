//ff:func feature=cli type=command control=sequence
//ff:what TestRecoverInternal — recoverInternal leaves a normal return alone and maps a panic to exit 3 with a report
package tangocli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRecoverInternal(t *testing.T) {
	run := func(fail bool) (code int, out string) {
		var w bytes.Buffer
		func() {
			defer recoverInternal(&w, &code)
			if fail {
				panic("boom")
			}
		}()
		return code, w.String()
	}
	if code, out := run(false); code != 0 || out != "" {
		t.Errorf("no panic: code=%d out=%q", code, out)
	}
	code, out := run(true)
	if code != 3 || !strings.HasPrefix(out, "tango: internal error (please report this bug): boom\n") {
		t.Errorf("panic: code=%d out=%q", code, out)
	}
}
