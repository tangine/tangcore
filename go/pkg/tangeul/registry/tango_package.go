//ff:type feature=tango type=model
//ff:what tangoPackage — a directory of TANGO documents read as one package
package registry

import "github.com/toulminhq/tangocore/go/pkg/diag"

// tangoPackage is a directory read as one TANGO package: Dir is the directory
// as reported (as given, or the referencing package's Dir joined with the See
// path), Abs its absolute path (the package identity), Docs the documents
// that were read, Diags the problems of the documents that could not be read
// (their parse diagnostics, or TGV-032), and Err the error when the directory
// itself could not be read.
type tangoPackage struct {
	Dir   string
	Abs   string
	Docs  []*packageDoc
	Diags diag.List
	Err   error
}
