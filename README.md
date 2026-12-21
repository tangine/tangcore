# tangocore

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow)](https://opensource.org/licenses/MIT)

TANGEUL is a markdown policy language compiled onto the [toulmin](https://github.com/toulminhq/toulmin) rule engine. A `tango:Cases` block compiles to a toulmin graph and only judges; execution is the ordered `do` statements of an endpoint or trigger body, each conditioned on a case.

The [TANGO CLI](https://github.com/toulminhq/tango) is generated from Yongol declarations in a separate checkout. This repository holds the TANGEUL toolchain, one folder per language, together with the grammar and diagnostic references they share. Each folder has its own README for installation, usage and API details.

> [!IMPORTANT]
> **Start with the question the application must answer.** For example, “Does this file violate any rule?” can be a parent case. Give each independent reason its own child case and express rebuttals and exceptions where they apply.
>
> Before adding a loop, a callback, or new syntax, check whether composing existing cases answers the question. Use `for each` when the workflow needs to act on each item.
>
> [Worked example for agents](go/MANUAL.md#design-a-judgment-from-the-top-down)

## Go quick start

Use Go 1.27.5 in a fresh parent directory. The workspace selects the local engine.

```sh
git clone https://github.com/toulminhq/toulmin.git
git clone https://github.com/toulminhq/tangostd.git
git clone https://github.com/toulminhq/tangocore.git
go work init ./toulmin/go ./tangostd/go ./tangocore/go
cd tangocore/go
go test ./pkg/parser -run '^TestParseSource$'
```

Run this example in the same module.

```go
package main

import (
    "fmt"
    "github.com/toulminhq/tangocore/go/pkg/parser"
)

func main() {
    src := "## tango:Subject\n- this document is `t` of `p`\n\n## tango:Cases\n- in case of `c`\n"
    doc, err := parser.ParseSource(src, "demo.md")
    if err != nil { panic(err) }
    fmt.Println(doc.Subject, len(doc.Cases)) // t 1
}
```

This example parses a declaration. Use the validator before generating executable code. The [Go manual](go/MANUAL.md) covers complete cases and workflows. The Go CLI lives in [tango](https://github.com/toulminhq/tango).

## Languages

| Language | Folder | Contents |
|---|---|---|
| Go | [go/](go/) | Reference implementation: parser, validator, evaluator, Go code generator, EN/KO codecs, the `.geul` binary stream, and the `pkg/check` host functions. [README](go/README.md) · [한국어](go/README.ko.md) · [MANUAL](go/MANUAL.md) |
| TypeScript | [ts/](ts/) | Native `tango gen` for Markdown and `tango check custom`. The latter checks TypeScript rule/do functions against the toulmin/ts function contract (reads source with TypeScript compiler API; entry: package.json `bin` `tango`). [README](ts/README.md) · [한국어](ts/README.ko.md) |
| Python | [py/](py/) | Native `tango gen` for Markdown and `tango check custom`. The latter checks Python rule/do functions against the toulmin/py function contract (reads source with `ast`; entry: `python -m tango`). [README](py/README.md) · [한국어](py/README.ko.md) |
| C | [c/](c/) | Native `tango gen` for Markdown and `tango check custom`. The latter checks C rule/do functions against the toulmin/c function contract (reads source with a narrow hand parser; entry: `make` → `build/tango`). [README](c/README.md) · [한국어](c/README.ko.md) |
| Rust | [rust/](rust/) | Native `tango gen` for Markdown and `tango check custom`. The latter checks Rust rule/do functions against the toulmin/rust function contract (reads source with `syn`; entry: cargo bin `tango`). [README](rust/README.md) · [한국어](rust/README.ko.md) |

## Shared references

- [TANGEUL.en.md](TANGEUL.en.md): English grammar reference
- [TANGEUL.ko.md](TANGEUL.ko.md): Korean grammar reference
- [DIAGNOSTICS.ko.md](DIAGNOSTICS.ko.md): diagnostic codes and the validation rulebook (Korean)

## Related

- [toulmin](https://github.com/toulminhq/toulmin): the rule engine TANGEUL compiles onto
- [tangostd](https://github.com/toulminhq/tangostd): standard host functions (rule, do) for TANGO documents

## Contributors

[Park Jun Woo](https://github.com/park-jun-woo) leads design and development. [OpenAI Codex](https://github.com/codex) and Claude contributed to the implementation and documentation.

## License

MIT. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
