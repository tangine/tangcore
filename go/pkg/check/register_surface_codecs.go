//ff:func feature=check type=util control=sequence
//ff:what registerSurfaceCodecs — wire the real EN and KO surface codecs (default build)
package check

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// registerSurfaceCodecs registers the production surface codecs — EN
// (plans/tango-en) and KO (plans/tango-ko) — so `tango encode` on an English or
// Korean .md and `tango decode --locale en|ko` both find a codec.
func registerSurfaceCodecs() {
	doc.RegisterCodec(en.ENCodec{})
	doc.RegisterCodec(ko.KoCodec{})
}
