package custom

import "regexp"

// folderPattern is a folder name under specs/internal that can be a Go
// import path element and a step of the TANGDOWN reference path
// internal/<path>: an ASCII letter or digit, then letters, digits, _, .
// or -, not ending with a dot. A leading _ or . never reaches it (the go
// tool skips such names; see scanEntry).
var folderPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9_.-]*[A-Za-z0-9_-])?$`)
