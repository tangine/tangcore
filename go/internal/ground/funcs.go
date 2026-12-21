//ff:type feature=cli type=model
//ff:what Host operation contract used by generated checks.
package ground

import "github.com/tangine/tangine/go/pkg/tangine"

var Funcs = tangine.Registry{
	"Apply": {Fn: Apply, Usage: `
in:
  action: any
`},
}
