//go:build !fakecodec

//ff:func feature=cli type=command control=sequence
//ff:what registerSurfaceCodecs — wire the real EN and KO surface codecs (default build)
package tangocli

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// registerSurfaceCodecs registers the production surface codecs — EN
// (plans/tango-en) and KO (plans/tango-ko) — so `tango encode` on an English or
// Korean .md and `tango decode --locale en|ko` both find a codec. This is the
// default build; the `fakecodec` build overrides it to leave "ko" free for the
// fake-codec CLI tests.
func registerSurfaceCodecs() {
	doc.RegisterCodec(en.ENCodec{})
	doc.RegisterCodec(ko.KoCodec{})
}
