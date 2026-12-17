//ff:type feature=tango type=model
//ff:what expressionStub — the stub of tangostd/expression for writeFuncsStubs: the functions shopTree and noCasesTree call
package translatego

// expressionStub is the host package of the test trees' See `expression`
// (github.com/toulminhq/tangostd/go/expression) as writeFuncsStubs takes it:
// the functions the trees call through it.
var expressionStub = map[string][]string{"github.com/toulminhq/tangostd/go/expression": {"IsGreaterThan", "IsLessThan", "IsTrue"}}
