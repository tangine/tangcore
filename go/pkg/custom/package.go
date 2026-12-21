//ff:type feature=custom type=model
//ff:what Package — specs/internal 아래 폴더 하나 = Go 패키지 하나(참조 경로·이름·파일·Funcs 항목·구조체·import)
package custom

// Package is one folder under specs/internal that holds .go files: one
// Go package. Path is the reference path TANGDOWN uses for it,
// "internal/<folder path>" with slashes (internal/pay/stripe); the
// generator copies the folder to the same path under arts/backend. Dir
// is the folder on disk.
//
// Name is the package clause of the first file in name order (files that
// disagree are TSV-001). Files are the .go files that parsed, in name
// order; _test.go files are not read. A file with syntax errors (TSP-002)
// adds nothing, so Name is "" and Files is empty when no file parsed.
//
// Funcs are the entries of the package's var Funcs = tangine.Registry{...}
// in source order (nil without Funcs): the functions TANGDOWN may call.
// Structs every package-level struct type; Imports every import
// of every file, in file then source order, not deduplicated.
type Package struct {
	Path    string
	Dir     string
	Name    string
	Files   []string
	Funcs   []Func
	Structs []Struct
	Imports []Import
}
