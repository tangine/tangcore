# tango

[![version](https://img.shields.io/badge/version-0.10.0-blue)](https://github.com/toulminhq/tango/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow)](https://opensource.org/licenses/MIT)

TANGEUL is a markdown policy language compiled onto the [toulmin](https://github.com/toulminhq/toulmin) rule engine. A `tango:Cases` block compiles to a toulmin graph and only judges; execution is the ordered `do` statements of an endpoint or trigger body, each conditioned on a case.

This repository holds the TANGEUL toolchain, one folder per language, together with the grammar and diagnostic references they share. Each folder has its own README for installation, usage and API details.

## Languages

| Language | Folder | Contents |
|---|---|---|
| Go | [go/](go/) | Reference implementation: parser, validator, evaluator, Go code generator, EN/KO codecs, the `.geul` binary stream, and the `tango` CLI (`tango check md`, `tango check custom`, …). [README](go/README.md) · [한국어](go/README.ko.md) · [MANUAL](go/MANUAL.md) |
| TypeScript | ts/ | Host function checker for TypeScript (in progress) |
| Python | py/ | Host function checker for Python (in progress) |
| C | c/ | Host function checker for C (in progress) |
| Rust | rust/ | Host function checker for Rust (in progress) |

## Shared references

- [TANGEUL.en.md](TANGEUL.en.md): English grammar reference
- [TANGEUL.ko.md](TANGEUL.ko.md): Korean grammar reference
- [DIAGNOSTICS.ko.md](DIAGNOSTICS.ko.md): diagnostic codes and the validation rulebook (Korean)

## Related

- [toulmin](https://github.com/toulminhq/toulmin): the rule engine TANGEUL compiles onto
- [tangostd](https://github.com/toulminhq/tangostd): standard host functions (rule, do) for TANGO documents

## License

MIT. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
