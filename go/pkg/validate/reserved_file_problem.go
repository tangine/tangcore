//ff:func feature=tango type=validator control=selection
//ff:what reservedFileProblem — why a generated Go file name is reserved (helper file, ignored by go, test file, build constraint), or ""
package validate

import "strings"

// reservedFileProblem returns why the go tool or generation gives the Go file
// name file a meaning other than "one document's generated code", or "" when
// it has none: the package helper file (HelperGoFile), a name starting with
// "_" or "." (the go tool ignores it), a name ending in _test (a test file),
// or a _GOOS/_GOARCH suffix (a build constraint, buildConstraintName).
func reservedFileProblem(file string) string {
	name := strings.TrimSuffix(file, ".go")
	switch {
	case file == HelperGoFile:
		return "is the helper file generated into every TANGO package"
	case strings.HasPrefix(file, "_") || strings.HasPrefix(file, "."):
		return "starts with _ or ., so the go tool ignores it"
	case strings.HasSuffix(name, "_test"):
		return "ends in _test, so the go tool treats it as a test file"
	case buildConstraintName(name):
		return "ends in a _GOOS/_GOARCH suffix, so the go tool builds it only for that platform"
	}
	return ""
}
