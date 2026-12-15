//ff:func feature=custom type=rule control=selection
//ff:what hostShape — 패키지 함수 시그니처로 rule·do 종류를 정한다. 제네릭·value 꼴(deprecated)·그 밖의 꼴은 종류 없음과 그 까닭
package custom

import (
	"go/ast"

	"github.com/toulminhq/tangocore/go/internal/check"
)

// valueShape is the signature key of the deprecated value form.
const valueShape = "toulmin.Context,toulmin.Backing->any,error"

// hostShape gives the kind of the package function d from its signature
// alone (q names the toulmin package in its file). A generic function is
// no rule or do. A signature in shapes gives its kind. Otherwise the kind
// is "" and the second result says why, to follow "Fn <name>" in a
// TSV-008 message.
func hostShape(d *ast.FuncDecl, q qualifiers) (Kind, string) {
	sig := typeKeys(d.Type.Params, q) + "->" + typeKeys(d.Type.Results, q)
	kind, ok := shapes[sig]
	switch {
	case contract(check.CheckingGenerichost, map[string]any{"generic": d.Type.TypeParams != nil}):
		return "", "has type parameters; a rule or do function is not generic"
	case ok:
		return kind, ""
	case contract(check.CheckingValuesignature, map[string]any{"signature": sig, "deprecated": valueShape}):
		return "", "has the deprecated value signature (toulmin.Context, toulmin.Backing) (any, error); write a do function that gives its results through out: in its Usage"
	default:
		return "", "is neither a rule func(toulmin.Context, toulmin.Backing) (float64, any) nor a do func(toulmin.Context, toulmin.Backing) error"
	}
}
