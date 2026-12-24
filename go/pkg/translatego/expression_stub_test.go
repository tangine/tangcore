//ff:type feature=tangdown type=model
//ff:what expressionStub — the stub of tangstd/expression for writeFuncsStubs: the functions shopTree and noCasesTree call
package translatego

// expressionStub is the host package of the test trees' See `expression`
// (github.com/tangine/tangstd/go/pkg/expression) as writeFuncsStubs takes it:
// the functions the trees call through it.
var expressionStub = map[string][]string{"github.com/tangine/tangstd/go/pkg/expression": {"IsGreaterThan", "IsLessThan", "IsTrue"}}
