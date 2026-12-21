//ff:func feature=check type=util control=sequence
//ff:what registerSurfaceCodecs — wire the real EN and KO surface codecs (default build)
package check

import (
	"github.com/tangine/tangcore/go/pkg/codec/en"
	"github.com/tangine/tangcore/go/pkg/codec/ko"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// registerSurfaceCodecs registers the production surface codecs — EN
// (plans/tangdown-en) and KO (plans/tangdown-ko) — so `tangdown encode` on an English or
// Korean .md and `tangdown decode --locale en|ko` both find a codec.
func registerSurfaceCodecs() {
	doc.RegisterCodec(en.ENCodec{})
	doc.RegisterCodec(ko.KoCodec{})
}
