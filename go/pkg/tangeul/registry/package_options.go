//ff:type feature=tangdown type=model
//ff:what PackageOptions — what the host tells the package check: the context keys it puts in before a body runs
package registry

// PackageOptions carries what the package check cannot read from the
// documents. HostKeys lists the context keys the host puts in before an
// endpoint or internal body runs (an HTTP bridge's request, the login
// claims, …): a body may read them from its first step (TGV-041). nil means
// the host's keys are unknown — then a key that no step of the body writes
// is taken to come from the host and only a read before the step that
// writes it is reported; a non-nil list (even an empty one) is complete, so
// a key outside it that no earlier step writes or requires is reported too.
type PackageOptions struct {
	HostKeys []string
	// Files maps each composed package directory (absolute path) to the
	// ordered source files supplied by its caller. Unlisted directories use disk.
	Files map[string][]string
}
