//ff:type feature=cli type=model
//ff:what Host operation contract used by generated checks.
package ground

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

var Funcs = toulmin.Registry{
	"Apply": {Fn: Apply, Usage: `
in:
  action: any
`},
}
