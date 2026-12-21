//ff:func feature=tangdown type=util control=sequence
//ff:what TestParse_NonExistent — a missing file gives nil
package tgignore

import "testing"

func TestParse_NonExistent(t *testing.T) {
	patterns := Parse("/nonexistent/.tgignore")
	if patterns != nil {
		t.Errorf("expected nil, got %v", patterns)
	}
}
