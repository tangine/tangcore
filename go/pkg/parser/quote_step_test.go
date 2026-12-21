//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestQuoteStep — opening, escaping, escaped byte, closing, and plain bytes
package parser

import "testing"

func TestQuoteStep(t *testing.T) {
	for _, tc := range []struct {
		c                     byte
		inQuote, escaped      bool
		wantQuote, wantEscape bool
	}{
		{'"', false, false, true, false},
		{'a', false, false, false, false},
		{'"', true, true, true, false},
		{'\\', true, false, true, true},
		{'"', true, false, false, false},
		{'a', true, false, true, false},
	} {
		q, e := quoteStep(tc.c, tc.inQuote, tc.escaped)
		if q != tc.wantQuote || e != tc.wantEscape {
			t.Errorf("quoteStep(%q, %v, %v) = %v %v", tc.c, tc.inQuote, tc.escaped, q, e)
		}
	}
}
