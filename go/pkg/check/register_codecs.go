//ff:func feature=check type=util control=sequence
//ff:what registerCodecs — register the available surface codecs once, on first use
package check

import "sync"

var registerCodecsOnce sync.Once

func registerCodecs() {
	registerCodecsOnce.Do(registerSurfaceCodecs)
}
