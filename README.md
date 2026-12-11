# tango

[![version](https://img.shields.io/badge/version-0.10.0-blue)](https://github.com/toulminhq/tango/releases)

[한국어](README.ko.md)

TANGEUL is a markdown policy language compiled onto the [toulmin](https://github.com/toulminhq/toulmin) rule engine, which this module imports as a dependency (`github.com/toulminhq/toulmin/go/pkg/toulmin`, v0.10.0). A `tango:Cases` block compiles straight to a `toulmin.Graph` and only judges; execution is the ordered `do` statements of a `tango:Provides` endpoint body or a `tango:Internal` trigger body, each conditioned on a case (`when`/`unless`) or unconditional, with a static effect summary for audit (compensation via `undo` is decision pending). This repository holds the TANGEUL toolchain: parser, validator, evaluator, Go code generator, EN/KO codecs, the `.geul` binary stream, and the `tango` CLI.

Judgment has three layers: an atomic judgment is a rule function (a Go host function, or a comparison of tangostd's `expression` package such as `IsAtLeast`, `IsIn`, `IsNotEmpty`, declared as a `tango:Rules` host rule); combination (warrants, rebuttals, exceptions, `don't`/`supersede` edges, `checking` another case) is a case; the conclusion is the toulmin evaluation. The expression-rule grammar (`` `n` when <condition> ``) is removed (TGP-020).

## Install

```bash
go install github.com/toulminhq/tango/cmd/tango@latest
```

## Usage

```bash
tango encode policy.md -o policy.geul   # absorb the .md surface into a .geul stream (locale auto-detected)
tango check policy.md                   # check one document (.md or .geul): validate + lint + Funcs
tango check services/                   # package-check every TANGO package under it, recursively
tango effects policy.geul pay           # static effect summary of endpoint "pay"
tango gen services/ --target go -o out/ # check, then generate every package under it: out/<package dir>/*.go
tango gen policy.md -t go -o out/       # check, then generate the package of the document's directory into out/
tango gen policy.geul -t go             # check, then generate one .geul document to stdout (-o DIR: DIR/policy.go)
tango decode policy.geul                # render the stream back to text (mode-1, byte-identical)
tango decode policy.geul --locale ko    # render the same stream as a Korean audit surface (mode-2)
```

`tango check <path>` on a file checks only that file, as a package of one document (the single-document rules): a `.md` is parsed in the language (Korean or English) of its `## tango:` section headers, a `.geul` is read with its tiling verified. On a directory it walks everything under it, and every directory holding TANGO documents is one package and gets the package check (`registry.CheckPackage`: the per-document rules plus the package rules). Directories without TANGO documents and non-TANGO files are skipped. Documents (packages) without errors then get the Funcs check (`gen.CheckFuncs`). Every diagnostic, error or warning, is one line on stderr, `path:line:col: CODE severity: message` (e.g. `orders/b.md:7:3: TGV-030 error: …`), sorted by path, line and column; line and column are 1-based, 0 when unknown. Funcs check errors are diagnostics too (TGV-033 to TGV-037, and TGV-040 when a referenced Go package cannot be read), sorted among the others. With no error, `ok` goes to stdout and the exit status is 0 (warnings alone succeed); with an error it is 1.

`.tgignore` in the directory given to `tango check <dir>` or `tango gen <dir>` leaves directories out of that walk. Its syntax and behaviour are gitignore's (the same as filefunc's `.ffignore`): `#` comments, `!` re-includes and the last matching pattern wins, a trailing `/` matches directories only, a leading or inner `/` anchors to that directory, `*`/`?`/`[...]` never cross `/`, `**` spans directories, and nothing inside an ignored directory can be re-included. Only that one file is read — not one in a parent directory — and without it nothing is left out; there are no default exclusions. A left-out directory is no package: it is not checked and not generated. A checked document whose See names a left-out TANGO package is an error (TGV-039), since its generated code would import a package that is not generated. A file named directly (`tango check a.md`, `tango gen a.md`) is processed whatever `.tgignore` says. `.tgignore` decides directories (packages): a pattern that names a single document file does not take it out of its package.

`tango gen <path> --target go -o <folder>` first checks `<path>` exactly as `tango check <path>` does (a directory: every package under it; a `.md`: the package of its directory; a `.geul`: that document), Funcs check included. Any error diagnostic stops it: the same lines `tango check` prints go to stderr, exit 1, nothing is generated. Warnings go to stderr and generation goes on. `--target` (`-t`) is required and `go` is the only target; a missing or unknown one is a usage error (exit 2). A directory or `.md` is generated package by package (`translatego.Translate`) into `-o`, at the package's place relative to the input (`services/shop` → `out/shop`): one `.go` per document, named after the document file, plus `tango_helpers.go`. Only those files are written — a file of the same name is overwritten, every other file under `-o` is left alone, nothing is deleted. A `.geul` is one document (helpers inline): to stdout without `-o`, to `<folder>/<name>.go` with it (an `-o` ending in `.go` is an error). Generated code imports another TANGO package by the Go import path of that package's **document** directory, and calls the host functions of its own package unqualified, so it builds as is when `-o` is the input directory itself (`tango gen services -t go -o services`).

Errors print once to stderr (usage text only for usage errors). Exit status: 0 success (warnings only), 1 validation/parse or I/O error, 2 usage error, 3 internal error. See [MANUAL.md](MANUAL.md#commands).

```
$ tango encode pkg/parser/testdata/transfer.md -o transfer.geul

$ tango check transfer.geul
ok

$ tango effects transfer.geul transfer
do   bank.withdraw        once (can withdraw / balance sufficient)
undo bank.refund               (can withdraw / balance sufficient)
do   bank.deposit         once (can deposit / recipient valid)
do   log.TransferComplete      (can deposit / recipient valid)
```

This output was produced under the previous case-attached model and is out of date; under the current spec the effect summary is the endpoint's own `do` statements (the updated output is pending).

## Packages

| Package | Description | Key API |
|---|---|---|
| `pkg/tango` | Runtime used by generated code: saga compensation, once guards | `Required`, `InitCompensation`, `PushCompensation`, `Compensate`, `OnceDone`, `Review` |
| `pkg/ast`, `pkg/parser` | Locale-independent AST; markdown to AST | `parser.Parse` |
| `pkg/validate`, `pkg/effects` | Structural checks and lint; static effect-summary analyzer | `validate.Diagnose`, `validate.Validate`, `effects.Closure` |
| `pkg/diag` | Coded diagnostics (code, severity, position, message) shared by the parsers and the validator; codes in [DIAGNOSTICS.ko.md](DIAGNOSTICS.ko.md) | `diag.Diagnostic`, `diag.List`, `diag.FromError` |
| `pkg/eval`, `pkg/gen`, `pkg/materialize`, `pkg/types` | Reference evaluator; Go codegen; file-backed list snapshots; field types | `eval.CompileDocument`, `gen.GenerateWithOptions` |
| `pkg/codec/en`, `pkg/codec/ko`, `pkg/codec/scan` | EN and KO surface codecs over a shared locale-blind span scanner | `codec/en.ENCodec`, `codec/ko.KoCodec` |
| `pkg/tangeul` | TANGEUL binary SSOT (`.geul` = one GEUL t002 DOC, TOULMIN codec): load/save, AST+prose tiling | `tangeul.Load`, `tangeul.Save` |
| `pkg/tangeul/registry` | TANGO packages: See path kind, package loading, the package check | `registry.DiagnosePackage`, `registry.CheckPackage`, `registry.TangoImports`, `registry.ReadDocument`, `registry.PackageDirs` |
| `pkg/translatego` | Single entry point of the direct translation path (`.md` → `.go`, not via `.geul`) | `translatego.Translate` |
| `cmd/tango`, `internal/tangocli` | CLI entry point and implementation | |

## translatego — the direct translation path

`pkg/translatego` is the single entry point of the direct path that translates `.md` documents to Go without going through `.geul`. The long-term canonical path is `.md → .geul → .go`; translatego bridges `.md → .go` directly in the meantime.

`translatego.Translate(dirs, opts)` checks each directory (one directory, one TANGO package) — Korean and English documents, the language told by their `## tango:` section headers — with `registry.CheckPackage` (parse TGP, per-document rules, package rules and references TGV/TGL). If any diagnostic is an error, nothing is generated and the error diagnostics are returned. Otherwise the calls are checked against Funcs (`gen.CheckFuncs`) and each package is generated with `gen.GeneratePackage`. Only `registry.TangoImports` decides the import paths of TANGO-package references. The output is `<document file name>.go` beside each document plus `tango_helpers.go` per package; writing them is the caller's job.

## Documentation

- [TANGEUL.en.md](TANGEUL.en.md) — English grammar reference
- [TANGEUL.ko.md](TANGEUL.ko.md) — Korean grammar reference
- [MANUAL.md](MANUAL.md) — manual for AI agents
- [DIAGNOSTICS.ko.md](DIAGNOSTICS.ko.md) — diagnostic codes and the validation rulebook (Korean)
- [test/README.md](test/README.md) — example documents and verification notes
- [pkg/tangeul/README.md](pkg/tangeul/README.md) — binary stream format

## Testing

```bash
go test ./...
```

## License

MIT. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
