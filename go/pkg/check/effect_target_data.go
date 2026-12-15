//ff:type feature=check type=model
//ff:what effectTargetData — resolved document and endpoint for the effects closure
package check

import "github.com/toulminhq/tangocore/go/pkg/ast"

type effectTargetData struct {
	document *ast.Document
	endpoint string
}
