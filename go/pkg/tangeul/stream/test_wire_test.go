//ff:type feature=tangdown type=model
//ff:what testWire — the 1-word SPAN width stream unit tests encode and decode with
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// testWire is the narrowest document width, used by unit tests that build
// records by hand.
var testWire = tangine.Wire{Span: 1}
