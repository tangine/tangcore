//ff:type feature=cli type=model
//ff:what localeStubs — the host packages the locale-pair documents call for writeFuncsStubs, with the functions they call
package tangocli

// localeStubs lists, as writeFuncsStubs takes them, the host packages the
// localePair documents call through See aliases (app/f, app/g) and the
// functions they call there.
var localeStubs = map[string][]string{
	"app/f": {"G", "K", "R", "S", "U"},
	"app/g": {"R"},
}
