//ff:type feature=cli type=model
//ff:what docStubs — the host packages of the example documents (transfer, access, order saga, loan) for writeFuncsStubs, with the functions they call
package tangocli

// docStubs lists, as writeFuncsStubs takes them, the host packages the
// example documents the command tests check and generate (the transfer and
// access documents, the order saga, the loan document of the force-locale
// fixture) call through See aliases, and the functions they call there.
var docStubs = map[string][]string{
	"app/loan":                           {"creditLow", "creditOK", "hasArrears", "isPreferred", "isStaff"},
	"bank/core":                          {"deposit", "hasBalance", "isFrozen", "isValidAccount", "withdraw"},
	"bank/policy":                        {"Allow", "Deny", "HasLicense", "IsIPBlocked", "IsInternalIP", "IsOverdrawn", "IsPending"},
	"github.com/toulminhq/tangocore/go/pkg/log": {"AccessResult", "OrderComplete", "TransferComplete"},
	"github.com/toulminhq/tangostd/go/expression": {"IsAtLeast", "IsAtMost", "IsGreaterThan", "IsLessThan", "NotEquals"},
	"shop/inventory": {"hasStock", "isDiscontinued", "reserve"},
	"shop/payment":   {"charge", "isCardBlocked", "isValidMethod"},
	"shop/shipping":  {"bookSlot", "isDeliverable"},
}
