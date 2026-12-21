//ff:type feature=tangdown type=model
//ff:what knownGOOS — the GOOS values a _<GOOS> file-name suffix turns into a build constraint (Go's internal/syslist.KnownOS)
package validate

// knownGOOS mirrors Go's internal/syslist.KnownOS: a Go file whose name ends
// in _<GOOS> (or _<GOOS>_<GOARCH>) builds only for that system.
var knownGOOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true,
	"hurd": true, "illumos": true, "ios": true, "js": true, "linux": true,
	"nacl": true, "netbsd": true, "openbsd": true, "plan9": true, "solaris": true,
	"wasip1": true, "windows": true, "zos": true,
}
