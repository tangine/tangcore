//ff:func feature=tangdown type=codegen control=selection
//ff:what standardModule — select the Go module for a language-neutral standard package
package gen

func standardModule(name string) string {
	switch name {
	case "source":
		return "tangast/"
	case "file", "storage", "session", "cache", "pgtypex":
		return "tangmodel/"
	case "auth", "authz", "mfa", "crypto", "redact":
		return "tangauth/"
	case "response", "client", "pagination":
		return "tangweb/"
	case "approve", "moderate", "price", "policy", "state", "feature":
		return "tangbiz/"
	case "google", "mail", "queue", "config":
		return "tanginfra/"
	}
	return "tangstd/"
}
