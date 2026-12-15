//ff:type feature=cli type=model
//ff:what stubEncodeCodec — default-build doc.Codec wrapper forcing Encode errors or a broken tiling, for runEncodeWith tests
package tangocli

import "github.com/toulminhq/tangocore/go/pkg/tangeul/doc"

// stubEncodeCodec wraps a real codec: Encode returns err when set, otherwise
// the inner codec's Doc, with its Blocks dropped when badTiling is set so
// doc.VerifyTiling fails.
type stubEncodeCodec struct {
	inner     doc.Codec
	err       error
	badTiling bool
}
