// Package mailer stands in for the host package newsletter/mailer that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package mailer

var Funcs = map[string]any{
	"hasSentToday":  nil,
	"isSubscribed":  nil,
	"logDigestSent": nil,
	"sendDigest":    nil,
}
