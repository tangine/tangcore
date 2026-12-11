//! The paths a file names: `use` trees, `extern crate`, paths in code and
//! `a::b` sequences inside macro calls. Names a `use` brings in are
//! expanded to their full path (`use std::fs; fs::read` → `std::fs::read`).

use std::collections::HashMap;

use proc_macro2::{TokenStream, TokenTree};
use syn::visit::{self, Visit};

use crate::source::{is_test_only, item_attrs, line_col, RsFile};

/// A path named in a file, at its 1-based line and byte column.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PathUse {
    pub segs: Vec<String>,
    pub line: usize,
    pub col: usize,
}

struct Collector<'a> {
    src: &'a str,
    uses: Vec<PathUse>,
    /// Paths of `use` leaves, not expanded again.
    use_leaves: Vec<PathUse>,
    aliases: HashMap<String, Vec<String>>,
}

impl Collector<'_> {
    fn push(&mut self, segs: Vec<String>, span: proc_macro2::Span) {
        let (line, col) = line_col(self.src, span.start());
        self.uses.push(PathUse { segs, line, col });
    }

    fn flatten(&mut self, tree: &syn::UseTree, prefix: Vec<String>, at: (usize, usize)) {
        let leaf = |c: &mut Self, segs: Vec<String>, alias: Option<String>| {
            if let Some(a) = alias.or_else(|| segs.last().cloned()) {
                if !segs.is_empty() {
                    c.aliases.insert(a, segs.clone());
                }
            }
            if !segs.is_empty() {
                c.use_leaves.push(PathUse {
                    segs,
                    line: at.0,
                    col: at.1,
                });
            }
        };
        match tree {
            syn::UseTree::Path(p) => {
                let mut segs = prefix;
                segs.push(p.ident.to_string());
                self.flatten(&p.tree, segs, at);
            }
            syn::UseTree::Name(n) if n.ident == "self" => leaf(self, prefix, None),
            syn::UseTree::Name(n) => {
                let mut segs = prefix;
                segs.push(n.ident.to_string());
                leaf(self, segs, None);
            }
            syn::UseTree::Rename(r) => {
                let mut segs = prefix;
                segs.push(r.ident.to_string());
                let alias = (r.rename != "_").then(|| r.rename.to_string());
                if alias.is_none() {
                    self.use_leaves.push(PathUse {
                        segs,
                        line: at.0,
                        col: at.1,
                    });
                } else {
                    leaf(self, segs, alias);
                }
            }
            syn::UseTree::Glob(_) => {
                if !prefix.is_empty() {
                    self.use_leaves.push(PathUse {
                        segs: prefix,
                        line: at.0,
                        col: at.1,
                    });
                }
            }
            syn::UseTree::Group(g) => {
                for t in &g.items {
                    self.flatten(t, prefix.clone(), at);
                }
            }
        }
    }

    /// `a::b::c` sequences in macro tokens (syn does not parse them).
    fn scan_tokens(&mut self, ts: TokenStream) {
        let toks: Vec<TokenTree> = ts.into_iter().collect();
        let mut i = 0;
        while i < toks.len() {
            match &toks[i] {
                TokenTree::Group(g) => {
                    self.scan_tokens(g.stream());
                    i += 1;
                }
                TokenTree::Ident(id) => {
                    let mut segs = vec![id.to_string()];
                    let mut j = i + 1;
                    while let (
                        Some(TokenTree::Punct(a)),
                        Some(TokenTree::Punct(b)),
                        Some(TokenTree::Ident(n)),
                    ) = (toks.get(j), toks.get(j + 1), toks.get(j + 2))
                    {
                        if a.as_char() != ':' || b.as_char() != ':' {
                            break;
                        }
                        segs.push(n.to_string());
                        j += 3;
                    }
                    if segs.len() >= 2 {
                        self.push(segs, id.span());
                    }
                    i = j;
                }
                _ => i += 1,
            }
        }
    }
}

impl<'ast> Visit<'ast> for Collector<'_> {
    fn visit_item(&mut self, i: &'ast syn::Item) {
        if !is_test_only(item_attrs(i)) {
            visit::visit_item(self, i);
        }
    }

    fn visit_impl_item_fn(&mut self, f: &'ast syn::ImplItemFn) {
        if !is_test_only(&f.attrs) {
            visit::visit_impl_item_fn(self, f);
        }
    }

    fn visit_item_use(&mut self, u: &'ast syn::ItemUse) {
        let span = u
            .leading_colon
            .map_or_else(|| syn::spanned::Spanned::span(&u.tree), |c| c.spans[0]);
        let at = line_col(self.src, span.start());
        self.flatten(&u.tree, Vec::new(), at);
    }

    fn visit_item_extern_crate(&mut self, e: &'ast syn::ItemExternCrate) {
        if !is_test_only(&e.attrs) {
            let (line, col) = line_col(self.src, e.ident.span().start());
            self.use_leaves.push(PathUse {
                segs: vec![e.ident.to_string()],
                line,
                col,
            });
        }
    }

    fn visit_path(&mut self, p: &'ast syn::Path) {
        if p.segments.len() >= 2 {
            let segs = p.segments.iter().map(|s| s.ident.to_string()).collect();
            let span = p
                .leading_colon
                .map_or_else(|| p.segments[0].ident.span(), |c| c.spans[0]);
            self.push(segs, span);
        }
        visit::visit_path(self, p);
    }

    fn visit_macro(&mut self, m: &'ast syn::Macro) {
        visit::visit_macro(self, m);
        self.scan_tokens(m.tokens.clone());
    }
}

/// Every path the file names, outside test-only items, in source order
/// of kind (use leaves, then paths in code), each expanded through the
/// file's `use` names once.
pub fn path_uses(f: &RsFile) -> Vec<PathUse> {
    let mut c = Collector {
        src: &f.src,
        uses: Vec::new(),
        use_leaves: Vec::new(),
        aliases: HashMap::new(),
    };
    for item in &f.ast.items {
        c.visit_item(item);
    }
    let expand = |u: &PathUse| -> PathUse {
        match c.aliases.get(&u.segs[0]) {
            Some(full)
                if !matches!(u.segs[0].as_str(), "crate" | "self" | "super") && full.len() > 1 =>
            {
                let mut segs = full.clone();
                segs.extend(u.segs[1..].iter().cloned());
                PathUse { segs, ..u.clone() }
            }
            _ => u.clone(),
        }
    };
    let mut out: Vec<PathUse> = c.use_leaves.iter().map(expand).collect();
    out.extend(c.uses.iter().map(expand));
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    fn uses(src: &str) -> Vec<String> {
        let f = RsFile {
            path: "a.rs".into(),
            src: src.into(),
            ast: syn::parse_file(src).unwrap(),
            module: Vec::new(),
        };
        path_uses(&f)
            .into_iter()
            .map(|u| format!("{}@{}:{}", u.segs.join("::"), u.line, u.col))
            .collect()
    }

    #[test]
    fn use_trees_are_flattened() {
        assert_eq!(
            uses("use std::{fs::{self, File}, io as i};\nuse reqwest::*;\nextern crate sqlx;\n"),
            [
                "std::fs@1:5",
                "std::fs::File@1:5",
                "std::io@1:5",
                "reqwest@2:5",
                "sqlx@3:14"
            ]
        );
    }

    #[test]
    fn code_paths_expand_use_names() {
        let got =
            uses("use std::fs;\nfn f() { let _ = fs::read(\"x\"); let _: std::net::TcpStream; }\n");
        assert_eq!(
            got,
            [
                "std::fs@1:5",
                "std::fs::read@2:18",
                "std::net::TcpStream@2:40"
            ]
        );
    }

    #[test]
    fn macro_tokens_are_scanned() {
        let got = uses("fn f() { println!(\"{:?}\", std::process::id()); }\n");
        assert_eq!(got, ["std::process::id@1:27"]);
    }

    #[test]
    fn test_only_items_are_left_out() {
        let got = uses(
            "#[cfg(test)]\nmod tests { use std::fs; }\n#[test]\nfn t() { std::fs::read(\"x\"); }\n",
        );
        assert!(got.is_empty(), "{got:?}");
    }
}
