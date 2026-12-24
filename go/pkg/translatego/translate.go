//ff:func feature=tangdown type=codegen control=sequence
//ff:what Translate — the direct .md → Go path: checks TANGDOWN package directories (KO and EN documents) and generates one Go package per directory

// Package translatego is the single entry point of TANGDOWN's direct translation path:
// it checks the TANGDOWN .md documents (Korean and English, each document's
// language told by its `## tangdown:` section headers) of one or more package
// directories and generates them to Go, without going through .geul. The
// long-term canonical path is .md → .geul → .go; this path translates .md to
// .go directly. It is a thin layer: reading, parsing, the package check and
// every See path's kind and import path come from tangeul/registry alone;
// the code comes from gen.GeneratePackage.
package translatego

import (
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Translate checks and generates the TANGDOWN packages dirs (each a directory,
// one package; give each once). Checking is registry.CheckPackage per
// directory — parse diagnostics (TGP), every document's single-document rules
// run as a member of its package, the package rules and the references to
// other TANGDOWN packages (TGV, TGL) — and then, when no diagnostic is an error,
// every alias-qualified call against its Go package's Funcs (gen.CheckFuncs).
// Generation is gen.GeneratePackage per directory that holds documents, with
// the import paths of the See aliases naming TANGDOWN packages from
// registry.TangdownImports and the definition loaders of opts.
//
// diags is every diagnostic of the check, warnings included. err is non-nil,
// and files nil, when the check found an error — err is then the error
// diagnostics (a diag.List) — or when the Funcs check, an import path or the
// generation failed (a plain error). files is, per directory in order, the Go
// file of each document (the document path with its extension replaced by
// .go, beside the document) and then the package's helper file
// (tangdown_helpers.go in the directory). Writing them is the caller's job.
func Translate(dirs []string, opts Options) (files []File, diags diag.List, err error) {
	pkgs, diags := checkPackages(dirs)
	if errs := diags.Filter(diagnostic.LevelCheck); errs != nil {
		return nil, diags, errs
	}
	if err := checkFuncs(pkgs); err != nil {
		return nil, diags, err
	}
	files, err = generatePackages(pkgs, opts)
	return files, diags, err
}
