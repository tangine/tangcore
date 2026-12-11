//! `check custom`: reads the module folders under PATH and runs the rules.

use std::collections::HashMap;
use std::fs;
use std::path::Path;

use crate::diag::{self, Diagnostic};
use crate::io::{self, Import};
use crate::paths::path_uses;
use crate::source::{parse_file, RsFile};
use crate::walk::{self, show};

/// The target of a run: tangostd or custom code, from the nearest
/// Cargo.toml at or above PATH that names a package.
pub fn is_std(path: &Path) -> bool {
    walk::nearest_crate(path).is_some_and(|(_, name)| name == "tangostd")
}

/// A module folder read: its shown path, crate and module path, files.
struct Package {
    path: String,
    krate: Option<(String, Vec<String>)>,
    files: Vec<RsFile>,
}

/// Checks the folder path and returns the diagnostics sorted.
pub fn check_dir(path: &Path) -> Vec<Diagnostic> {
    let std = is_std(path);
    let walked = walk::walk(path, std);
    let mut diags = walked.diags;
    let mut pkgs = Vec::new();
    for (dir, rel) in walked.packages {
        let module = dir
            .krate
            .as_ref()
            .map(|(_, m)| m.clone())
            .unwrap_or_default();
        let mut files = Vec::new();
        for f in &dir.files {
            match parse_file(f, &module) {
                Ok(rf) => files.push(rf),
                Err(d) => diags.push(d),
            }
        }
        let p = dir.path(&rel);
        diags.extend(crate::funcs::check_package(&p, &files, dir.binary_root));
        pkgs.push(Package {
            path: p,
            krate: dir.krate,
            files,
        });
    }
    if std {
        diags.extend(db_diags(&pkgs));
        for m in &walked.manifests {
            diags.extend(io::cargo_db_diags(&m.file, &m.ident, &m.text));
        }
        for p in &walked.interfaces {
            let file = show(p);
            match fs::read_to_string(p) {
                Ok(src) => diags.extend(io::db_contract(&file, &src)),
                Err(e) => diags.push(Diagnostic::new(
                    &file,
                    0,
                    0,
                    crate::codes::READ,
                    e.to_string(),
                )),
            }
        }
    } else {
        for p in &pkgs {
            for f in &p.files {
                diags.extend(io::io_diags(&p.path, &f.path, &path_uses(f)));
            }
        }
    }
    diag::sort(&mut diags);
    diags
}

/// TSV-012 over the module folders: the first use in each file of a
/// database crate or of another module folder of the same crate.
fn db_diags(pkgs: &[Package]) -> Vec<Diagnostic> {
    let index: HashMap<(String, Vec<String>), usize> = pkgs
        .iter()
        .enumerate()
        .filter_map(|(i, p)| p.krate.clone().map(|k| (k, i)))
        .collect();
    let mut imports: Vec<Vec<Import>> = Vec::new();
    for (i, p) in pkgs.iter().enumerate() {
        let mut imps = Vec::new();
        let by_mod: HashMap<Vec<String>, usize> = match &p.krate {
            Some((k, _)) => index
                .iter()
                .filter(|((kk, _), _)| kk == k)
                .map(|((_, m), &j)| (m.clone(), j))
                .collect(),
            None => HashMap::new(),
        };
        let own = p.krate.as_ref().map(|(_, m)| m.clone()).unwrap_or_default();
        for f in &p.files {
            let mut seen = Vec::new();
            for u in path_uses(f) {
                let (name, pkg) = if io::is_db_import(&u.segs[0]) {
                    (u.segs[0].clone(), None)
                } else if let Some(j) =
                    io::resolve(&u.segs, &f.module, &own, &by_mod).filter(|&j| j != i)
                {
                    (pkgs[j].path.clone(), Some(j))
                } else {
                    continue;
                };
                if seen.contains(&name) {
                    continue;
                }
                seen.push(name.clone());
                imps.push(Import {
                    name,
                    pkg,
                    file: f.path.clone(),
                    line: u.line,
                    col: u.col,
                });
            }
        }
        imports.push(imps);
    }
    let names: Vec<String> = pkgs.iter().map(|p| p.path.clone()).collect();
    io::db_import_diags(&names, &imports)
}
