// Code generated from codes.yaml by generateCodes (generate_codes_test.go). DO NOT EDIT.

package custom

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (CodeInfos;
// yongl explain <code>). The level follows the kind letter (codeLevel).
const (
	CodeRead          = "TSP-001" // a folder or a file the checker reads (under specs/internal or the checked package tree) cannot be read
	CodeSyntax        = "TSP-002" // .go file of a checked package has a Go syntax error (go/parser rejects it)
	CodeRootFile      = "TSP-003" // .go file sits directly in specs/internal/, not in a package folder internal/<path>/ (specs layout only)
	CodeStrayFile     = "TSP-004" // file under specs/internal is neither a .go file nor an ignored .md note (specs layout only)
	CodeGoIgnored     = "TSP-005" // file or folder under the checked folder starts with _, so the go tool would ignore it
	CodeFolderName    = "TSP-006" // folder name under the checked folder is not a Go import path element (letters, digits, _ . -)
	CodePackageName   = "TSV-001" // .go files in one package folder declare different package names
	CodeEmptyPackage  = "TSV-002" // folder under specs/internal has no .go file and no package folder inside it (specs layout only)
	CodePackageMain   = "TSV-003" // .go file of a checked package declares package main, which cannot be imported
	CodeDuplicate     = "TSV-006" // package-level name is declared twice in one checked package (across its files)
	CodeFuncsLiteral  = "TSV-007" // var Funcs of a checked package cannot be read statically (not a toulmin.Registry literal of string keys and keyed entries)
	CodeFuncsEntry    = "TSV-008" // Funcs entry of a checked package is not a rule or do function of that package
	CodeFuncsUsage    = "TSV-009" // Usage of a Funcs entry in a checked package is invalid (toulmin.ParseUsage rejects it, or a rule has out:)
	CodeUnregistered  = "TSV-010" // exported rule or do function of a checked package is missing from its var Funcs
	CodeIO            = "TSV-011" // custom Go code (not the tangostd module) does I/O (imports a database, network, process or file I/O package, or calls a file function of os)
	CodeDBImport      = "TSV-012" // tangostd code imports a SQL database access package (database/sql, pgx but pgx/v5/pgtype, lib/pq), directly or through another package read in the same run
	CodeDBContract    = "TSV-013" // interface.yaml of a tangostd package declares a database contract (SQL port, canonical DDL or queries, SQL statement or postgres implementation)
	CodeStub          = "TSV-014" // rule or do function of a checked package is a stub (its body is empty, a lone panic, or a single return of zero values)
	CodePanic         = "TSV-015" // custom Go code calls panic outside an init function
	CodeContextAssert = "TSV-016" // custom Go code asserts the type of a value read from toulmin Context or Backing without the comma-ok form
	CodeUnmarshal     = "TSV-017" // custom Go code drops the error of json, yaml, toml or xml Unmarshal
	CodeFirstIndex    = "TSV-018" // custom Go code reads x[0] without a length check of x in the same function
	CodeMapDeref      = "TSV-019" // custom Go code reads a field of an element of a map with pointer values (m[k].F), which is nil for a missing key
	CodeGetDeref      = "TSV-020" // custom Go code reads a field straight off the result of a Get or Find method (x.GetY().F), which may be nil
	CodeDoHTTPStatus  = "TSV-021" // a DoFunc sets an HTTP error status directly or through a local helper
)
