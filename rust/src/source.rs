//! Reading and parsing `.rs` files with syn, and positions in them.

use std::fs;
use std::path::Path;

use proc_macro2::LineColumn;
use syn::spanned::Spanned;

use crate::codes;
use crate::diag::Diagnostic;
use crate::walk::show;

/// A parsed `.rs` file of a module folder.
pub struct RsFile {
    pub path: String,
    pub src: String,
    pub ast: syn::File,
    /// The file's own module below the crate's `src/`: the folder's module
    /// path, then the file stem unless it is `mod`, `lib` or `main`.
    pub module: Vec<String>,
}

impl RsFile {
    /// The 1-based line and byte column of a syn span start.
    pub fn pos(&self, s: impl Spanned) -> (usize, usize) {
        line_col(&self.src, s.span().start())
    }
}

/// Converts a proc-macro2 line (1-based) and character column (0-based)
/// into a 1-based line and byte column. Line 0 (no position) gives 0, 0.
pub fn line_col(src: &str, lc: LineColumn) -> (usize, usize) {
    if lc.line == 0 {
        return (0, 0);
    }
    let text = src.lines().nth(lc.line - 1).unwrap_or("");
    let bytes: usize = text.chars().take(lc.column).map(char::len_utf8).sum();
    (lc.line, bytes + 1)
}

/// The 1-based line and byte column of byte offset off in src.
pub fn offset_pos(src: &str, off: usize) -> (usize, usize) {
    let before = &src.as_bytes()[..off];
    let line = before.iter().filter(|&&b| b == b'\n').count() + 1;
    let start = before
        .iter()
        .rposition(|&b| b == b'\n')
        .map_or(0, |i| i + 1);
    (line, off - start + 1)
}

/// Reads and parses the file p of module folder `module`: TSP-001 when it
/// cannot be read, TSP-002 at the first syntax error syn reports. A file
/// that does not parse adds nothing.
pub fn parse_file(p: &Path, module: &[String]) -> Result<RsFile, Diagnostic> {
    let path = show(p);
    let src = fs::read_to_string(p)
        .map_err(|e| Diagnostic::new(&path, 0, 0, codes::READ, e.to_string()))?;
    let ast = syn::parse_file(&src).map_err(|e| {
        let (line, col) = line_col(&src, e.span().start());
        let (line, col) = if line == 0 { (1, 1) } else { (line, col) };
        Diagnostic::new(&path, line, col, codes::SYNTAX, e.to_string())
    })?;
    let mut m = module.to_vec();
    let stem = p
        .file_stem()
        .map(|s| s.to_string_lossy().to_string())
        .unwrap_or_default();
    if !matches!(stem.as_str(), "mod" | "lib" | "main") {
        m.push(stem);
    }
    Ok(RsFile {
        path,
        src,
        ast,
        module: m,
    })
}

/// Whether attributes mark an item as test-only: `#[test]`, `#[cfg(test)]`
/// or `#[cfg(all(.., test, ..))]`. Such items are not read, as test files
/// are not.
pub fn is_test_only(attrs: &[syn::Attribute]) -> bool {
    attrs.iter().any(|a| {
        if a.path().is_ident("test") {
            return true;
        }
        if !a.path().is_ident("cfg") {
            return false;
        }
        let Ok(list) = a.meta.require_list() else {
            return false;
        };
        let s: String = list.tokens.to_string().split_whitespace().collect();
        s == "test"
            || s.strip_prefix("all(")
                .and_then(|r| r.strip_suffix(')'))
                .is_some_and(|inner| inner.split(',').any(|p| p == "test"))
    })
}

/// The attributes of an item (empty for kinds without any).
pub fn item_attrs(i: &syn::Item) -> &[syn::Attribute] {
    use syn::Item::*;
    match i {
        Const(x) => &x.attrs,
        Enum(x) => &x.attrs,
        ExternCrate(x) => &x.attrs,
        Fn(x) => &x.attrs,
        ForeignMod(x) => &x.attrs,
        Impl(x) => &x.attrs,
        Macro(x) => &x.attrs,
        Mod(x) => &x.attrs,
        Static(x) => &x.attrs,
        Struct(x) => &x.attrs,
        Trait(x) => &x.attrs,
        TraitAlias(x) => &x.attrs,
        Type(x) => &x.attrs,
        Union(x) => &x.attrs,
        Use(x) => &x.attrs,
        _ => &[],
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn line_col_counts_bytes_from_one() {
        let src = "ab\n가나x\n";
        assert_eq!(line_col(src, LineColumn { line: 2, column: 2 }), (2, 7));
        assert_eq!(line_col(src, LineColumn { line: 1, column: 0 }), (1, 1));
        assert_eq!(line_col(src, LineColumn { line: 0, column: 0 }), (0, 0));
    }

    #[test]
    fn offset_pos_counts_bytes_from_one() {
        let src = "a: 1\n가 query: x\n";
        let off = src.find("query").unwrap();
        assert_eq!(offset_pos(src, off), (2, 5));
        assert_eq!(offset_pos(src, 0), (1, 1));
    }

    #[test]
    fn test_only_attributes() {
        let f: syn::File = syn::parse_str(
            "#[cfg(test)] mod a {} #[cfg(all(unix, test))] fn b() {} #[test] fn c() {} #[cfg(not(test))] fn d() {} fn e() {}",
        )
        .unwrap();
        let got: Vec<bool> = f
            .items
            .iter()
            .map(|i| is_test_only(item_attrs(i)))
            .collect();
        assert_eq!(got, [true, true, true, false, false]);
    }
}
