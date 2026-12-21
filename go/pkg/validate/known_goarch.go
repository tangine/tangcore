//ff:type feature=tangdown type=model
//ff:what knownGOARCH — the GOARCH values a _<GOARCH> file-name suffix turns into a build constraint (Go's internal/syslist.KnownArch)
package validate

// knownGOARCH mirrors Go's internal/syslist.KnownArch: a Go file whose name
// ends in _<GOARCH> (or _<GOOS>_<GOARCH>) builds only for that architecture.
var knownGOARCH = map[string]bool{
	"386": true, "amd64": true, "amd64p32": true, "arm": true, "armbe": true,
	"arm64": true, "arm64be": true, "loong64": true, "mips": true, "mipsle": true,
	"mips64": true, "mips64le": true, "mips64p32": true, "mips64p32le": true, "ppc": true,
	"ppc64": true, "ppc64le": true, "riscv": true, "riscv64": true, "s390": true,
	"s390x": true, "sparc": true, "sparc64": true, "wasm": true,
}
