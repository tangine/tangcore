//ff:type feature=check type=model
//ff:what Funcs — TANGDOWN language services available to the generated controller
package check

import "github.com/tangine/tangine/go/pkg/tangine"

var Funcs = tangine.Registry{
	"InspectPath": {Fn: InspectPath, Usage: `
in:
  path: string
out:
  path: string
  directory: bool
  extension: string
`},
	"ScanTree": {Fn: ScanTree, Usage: `
in:
  path: string
out:
  diagnostics: any
`},
	"ScanDocument": {Fn: ScanDocument, Usage: `
in:
  path: string
out:
  diagnostics: any
  document: any
`},
	"ScanPackage": {Fn: ScanPackage, Usage: `
in:
  path: string
out:
  diagnostics: any
`},
	"FormatDiagnostics": {Fn: FormatDiagnostics, Usage: `
in:
  diagnostics: any
out:
  lines: any
  failed: bool
`},
	"RejectDiagnostics": {Fn: RejectDiagnostics, Usage: `
in:
  lines: any
`},
	"ReportWarnings": {Fn: ReportWarnings, Usage: `
in:
  lines: any
  message: string
`},
	"RejectFile": {Fn: RejectFile, Usage: `
in:
  path: string
`},
	"ScanCustom": {Fn: ScanCustom, Usage: `
in:
  path: string
out:
  diagnostics: any
`},
	"ReportCustom": {Fn: ReportCustom, Usage: `
in:
  diagnostics: any
out:
  checks: int64
`},
	"RejectCustom": {Fn: RejectCustom, Usage: `
in:
  path: string
  checks: int64
`},
	"GeneratePackages": {Fn: GeneratePackages, Usage: `
in:
  path: string
  directory: bool
  out: string
`},
	"GenerateDocument": {Fn: GenerateDocument, Usage: `
in:
  path: string
  document: any
  out: string
`},
	"ReadExecutable": {Fn: ReadExecutable, Usage: `
in:
  path: string
out:
  document: any
`},
	"PrintAst": {Fn: PrintAst, Usage: `
in:
  document: any
`},
	"EffectTarget": {Fn: EffectTarget, Usage: `
in:
  path: string
  endpoint: string
  dir: string
out:
  target: any
`},
	"PrintEffects": {Fn: PrintEffects, Usage: `
in:
  target: any
`},
	"TranslateFile": {Fn: TranslateFile, Usage: `
in:
  path: string
  to: string
out:
  files: any
`},
	"TranslateTree": {Fn: TranslateTree, Usage: `
in:
  path: string
  to: string
  out: string
out:
  files: any
`},
	"WriteTranslation": {Fn: WriteTranslation, Usage: `
in:
  files: any
  out: string
`},
	"EncodeSurface": {Fn: EncodeSurface, Usage: `
in:
  path: string
out:
  document: any
`},
	"SaveDocument": {Fn: SaveDocument, Usage: `
in:
  document: any
  path: string
  out: string
`},
	"RenderDocument": {Fn: RenderDocument, Usage: `
in:
  document: any
  locale: string
out:
  text: any
`},
	"WriteSurface": {Fn: WriteSurface, Usage: `
in:
  text: any
  out: string
`},
}
