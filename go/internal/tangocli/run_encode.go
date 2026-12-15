//ff:func feature=cli type=command control=sequence
//ff:what runEncode — encode a .md surface into .geul via the registered codec for its locale
package tangocli

import (
	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// runEncode is the `tango encode` RunE: runEncodeWith over the process-wide
// codec registry (doc.LookupCodec). The lookup is injected so every branch of
// runEncodeWith — including a locale with no codec and a codec emitting a
// broken tiling — is testable in the default build.
func runEncode(cmd *cobra.Command, args []string) error {
	return runEncodeWith(cmd, args, doc.LookupCodec)
}
