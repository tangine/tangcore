package custom

import "regexp"

// codePattern is the shape of every code of this package: TS (the SSOT
// of tangostd and custom Go functions), the kind letter (P parse, V
// validate, L lint), a hyphen and a three-digit number. Group 1 holds the
// kind letter. It is the TS part of yongol pkg/diagnostic's code shape.
var codePattern = regexp.MustCompile(`^TS([PVL])-[0-9]{3}$`)
