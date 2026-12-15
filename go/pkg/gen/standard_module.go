//ff:func feature=tango type=codegen control=selection
//ff:what standardModule — select the Go module for a language-neutral standard package
package gen

func standardModule(name string) string {
	switch name {
	case "source":
		return "tangoast/"
	case "file", "storage", "session", "cache", "pgtypex":
		return "tangomodel/"
	case "auth", "authz", "mfa", "crypto", "redact":
		return "tangoauth/"
	case "response", "client", "pagination":
		return "tangoweb/"
	case "approve", "moderate", "price", "policy", "state", "feature":
		return "tangobiz/"
	case "google", "mail", "queue", "config":
		return "tangoinfra/"
	}
	return "tangostd/"
}
