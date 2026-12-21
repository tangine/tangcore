//ff:type feature=tangdown type=model
//ff:what transferStubs — the host packages of the transfer example documents for writeFuncsStubs, with the functions the documents call
package tangeul

// transferStubs lists, as writeFuncsStubs takes them, the host packages the
// transfer example documents call through See aliases and the functions they
// call there.
var transferStubs = map[string][]string{
	"bank/core":                          {"deposit", "hasBalance", "isFrozen", "isValidAccount", "withdraw"},
	"github.com/tangine/tangcore/go/pkg/log": {"TransferComplete"},
}
