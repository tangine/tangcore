//! Diagnostics: one line `file:line:col: CODE [level]: message` each.

use std::fmt;

use crate::codes;

/// One diagnostic. Line and column are 1-based, the column in bytes; a
/// diagnostic on a whole file or folder has line and column 0.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Diagnostic {
    pub file: String,
    pub line: usize,
    pub col: usize,
    pub code: &'static str,
    pub message: String,
}

impl Diagnostic {
    pub fn new(file: &str, line: usize, col: usize, code: &'static str, message: String) -> Self {
        Diagnostic {
            file: file.to_string(),
            line,
            col,
            code,
            message,
        }
    }

    /// The level of the code: check or lint.
    pub fn level(&self) -> &'static str {
        codes::level(self.code)
    }
}

impl fmt::Display for Diagnostic {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "{}:{}:{}: {} [{}]: {}",
            self.file,
            self.line,
            self.col,
            self.code,
            self.level(),
            self.message
        )
    }
}

/// Sorts diagnostics by file, line, column, then code; ties keep their
/// order (Go `custom.Sort`).
pub fn sort(diags: &mut [Diagnostic]) {
    diags.sort_by(|a, b| {
        (a.file.as_str(), a.line, a.col, a.code).cmp(&(b.file.as_str(), b.line, b.col, b.code))
    });
}

/// The number of check and lint diagnostics.
pub fn counts(diags: &[Diagnostic]) -> (usize, usize) {
    let checks = diags.iter().filter(|d| d.level() == "check").count();
    (checks, diags.len() - checks)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn d(file: &str, line: usize, col: usize, code: &'static str, msg: &str) -> Diagnostic {
        Diagnostic::new(file, line, col, code, msg.to_string())
    }

    #[test]
    fn display_is_file_line_col_code_level_message() {
        assert_eq!(
            d("src/a/mod.rs", 3, 9, codes::UNREGISTERED, "x").to_string(),
            "src/a/mod.rs:3:9: TSV-010 [check]: x"
        );
        assert_eq!(
            d("src/a", 0, 0, codes::READ, "y").to_string(),
            "src/a:0:0: TSP-001 [check]: y"
        );
        assert_eq!(
            d("f", 1, 1, "TSL-001", "z").to_string(),
            "f:1:1: TSL-001 [lint]: z"
        );
    }

    #[test]
    fn sort_is_by_file_line_col_code_and_stable() {
        let mut ds = vec![
            d("b.rs", 1, 1, codes::DUPLICATE, "1"),
            d("a.rs", 2, 1, codes::DUPLICATE, "2"),
            d("a.rs", 1, 5, codes::UNREGISTERED, "3"),
            d("a.rs", 1, 5, codes::FUNCS_ENTRY, "4"),
            d("a.rs", 1, 5, codes::FUNCS_ENTRY, "5"),
            d("a.rs", 1, 2, codes::UNREGISTERED, "6"),
        ];
        sort(&mut ds);
        let order: Vec<&str> = ds.iter().map(|d| d.message.as_str()).collect();
        assert_eq!(order, ["6", "4", "5", "3", "2", "1"]);
    }

    #[test]
    fn counts_split_check_and_lint() {
        let ds = vec![
            d("a", 1, 1, codes::IO, ""),
            d("a", 1, 1, "TSL-001", ""),
            d("a", 1, 1, codes::SYNTAX, ""),
        ];
        assert_eq!(counts(&ds), (2, 1));
    }
}
