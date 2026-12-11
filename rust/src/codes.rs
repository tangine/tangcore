//! Diagnostic codes. `../go/pkg/custom/codes.yaml` is the single source of
//! the TSP/TSV/TSL codes: it is not copied here. The tests read it and
//! check that every code emitted here is a live code of it with the same
//! Go name.

/// TSP-001: a folder or file cannot be read.
pub const READ: &str = "TSP-001";
/// TSP-002: a `.rs` file has a Rust syntax error (syn rejects it).
pub const SYNTAX: &str = "TSP-002";
/// TSP-006: a folder below a crate's `src/` cannot be a module name.
pub const FOLDER_NAME: &str = "TSP-006";
/// TSV-003: a binary crate cannot be imported.
pub const PACKAGE_MAIN: &str = "TSV-003";
/// TSV-006: a name is declared twice in a module folder.
pub const DUPLICATE: &str = "TSV-006";
/// TSV-007: `FUNCS` or one of its entries cannot be read.
pub const FUNCS_LITERAL: &str = "TSV-007";
/// TSV-008: a `FUNCS` entry is no rule or do function of the folder.
pub const FUNCS_ENTRY: &str = "TSV-008";
/// TSV-009: a `FUNCS` entry has an invalid usage.
pub const FUNCS_USAGE: &str = "TSV-009";
/// TSV-010: a public rule or do function is not in `FUNCS`.
pub const UNREGISTERED: &str = "TSV-010";
/// TSV-011: custom code does I/O.
pub const IO: &str = "TSV-011";
/// TSV-012: tangostd reaches a database crate.
pub const DB_IMPORT: &str = "TSV-012";
/// TSV-013: a tangostd interface.yaml declares a database contract.
pub const DB_CONTRACT: &str = "TSV-013";

/// The level of code, from its letter as in Go (`codeLevel`): TSP and
/// TSV are check, TSL is lint.
pub fn level(code: &str) -> &'static str {
    if code.as_bytes().get(2) == Some(&b'L') {
        "lint"
    } else {
        "check"
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use yaml_rust2::YamlLoader;

    /// The code table of the Go checker, the single source.
    const CODES_YAML: &str = include_str!("../../go/pkg/custom/codes.yaml");

    /// Every code this checker emits, with its Go name in codes.yaml.
    const EMITTED: &[(&str, &str)] = &[
        (READ, "CodeRead"),
        (SYNTAX, "CodeSyntax"),
        (FOLDER_NAME, "CodeFolderName"),
        (PACKAGE_MAIN, "CodePackageMain"),
        (DUPLICATE, "CodeDuplicate"),
        (FUNCS_LITERAL, "CodeFuncsLiteral"),
        (FUNCS_ENTRY, "CodeFuncsEntry"),
        (FUNCS_USAGE, "CodeFuncsUsage"),
        (UNREGISTERED, "CodeUnregistered"),
        (IO, "CodeIO"),
        (DB_IMPORT, "CodeDBImport"),
        (DB_CONTRACT, "CodeDBContract"),
    ];

    /// (code, name, retired) of every entry of codes.yaml in file order.
    fn code_infos() -> Vec<(String, String, bool)> {
        let docs = YamlLoader::load_from_str(CODES_YAML).expect("codes.yaml is valid YAML");
        let list = docs[0].as_vec().expect("codes.yaml is a list");
        list.iter()
            .map(|c| {
                (
                    c["code"].as_str().unwrap_or_default().to_string(),
                    c["name"].as_str().unwrap_or_default().to_string(),
                    c["retired"].as_bool().unwrap_or(false),
                )
            })
            .collect()
    }

    #[test]
    fn emitted_codes_are_live_codes_of_codes_yaml() {
        let infos = code_infos();
        for (code, name) in EMITTED {
            let Some((_, n, retired)) = infos.iter().find(|i| i.0 == *code) else {
                panic!("{code} is not in codes.yaml");
            };
            assert_eq!(n, name, "{code} has another meaning in codes.yaml");
            assert!(!retired, "{code} is retired");
        }
    }

    #[test]
    fn codes_yaml_has_every_code_once() {
        let codes: Vec<String> = code_infos().into_iter().map(|i| i.0).collect();
        assert!(codes.contains(&"TSP-001".into()) && codes.contains(&"TSV-013".into()));
        let mut sorted = codes.clone();
        sorted.sort();
        sorted.dedup();
        assert_eq!(sorted.len(), codes.len());
    }

    #[test]
    fn level_follows_the_letter() {
        assert_eq!(level("TSP-002"), "check");
        assert_eq!(level("TSV-010"), "check");
        assert_eq!(level("TSL-001"), "lint");
    }
}
