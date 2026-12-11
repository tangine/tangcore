//! Reading the folder tree: which folders are module folders, which crate
//! they belong to, and the target (tangostd or custom code).

use std::fs;
use std::path::{Path, PathBuf};

use crate::codes;
use crate::diag::Diagnostic;

/// Folders never read: build output and cargo's non-library targets.
const SKIPPED_DIRS: &[&str] = &["target", "tests", "benches", "examples"];

/// The interface contract file of a tangostd module (TSV-013).
pub const INTERFACE_FILE: &str = "interface.yaml";

/// A folder of `.rs` files read as one module folder (the unit of
/// toulmin's `Registry::check`).
#[derive(Debug)]
pub struct PkgDir {
    /// The `.rs` files, test files left out (`tests.rs`, `*_test.rs`).
    pub files: Vec<PathBuf>,
    /// The crate (identifier) and module path below its `src/`, or None
    /// for a folder outside any crate's `src/`.
    pub krate: Option<(String, Vec<String>)>,
    /// The folder is `src/` of a crate with `src/main.rs` and no
    /// `src/lib.rs`: a binary crate.
    pub binary_root: bool,
}

impl PkgDir {
    /// The module path in messages: `crate::a::b` with the crate's
    /// identifier, or the folder below PATH (`.` for PATH itself).
    pub fn path(&self, rel: &[String]) -> String {
        match &self.krate {
            Some((k, mods)) => std::iter::once(k.clone())
                .chain(mods.iter().cloned())
                .collect::<Vec<_>>()
                .join("::"),
            None if rel.is_empty() => ".".into(),
            None => rel.join("/"),
        }
    }
}

/// A crate met in the walk: its manifest (shown path, text) and identifier.
#[derive(Debug)]
pub struct CrateManifest {
    pub file: String,
    pub text: String,
    pub ident: String,
}

/// What the walk found.
#[derive(Debug, Default)]
pub struct Walked {
    pub packages: Vec<(PkgDir, Vec<String>)>,
    pub manifests: Vec<CrateManifest>,
    pub interfaces: Vec<PathBuf>,
    pub diags: Vec<Diagnostic>,
}

/// Where a folder sits.
#[derive(Clone)]
enum Place {
    /// Outside any crate: every folder is read, with its path below PATH.
    Loose(Vec<String>),
    /// A crate's root folder (it holds Cargo.toml with a package name).
    CrateRoot(String),
    /// A folder of a crate outside `src/`: nothing read but nested crates.
    Other,
    /// `src/` of a crate or a folder below it: the module path.
    Src(String, Vec<String>),
}

/// The shown form of p, as Go's filepath.Join gives it: no leading `./`.
pub fn show(p: &Path) -> String {
    let s = p.to_string_lossy().to_string();
    let mut t = s.as_str();
    while let Some(rest) = t.strip_prefix("./") {
        t = rest;
    }
    if t.is_empty() {
        ".".into()
    } else {
        t.to_string()
    }
}

/// The package name of a Cargo.toml (`name` in `[package]`), if any.
pub fn package_name(manifest: &str) -> Option<String> {
    let mut in_package = false;
    for line in manifest.lines() {
        let t = line.trim();
        if t.starts_with('[') {
            in_package = t == "[package]";
            continue;
        }
        if !in_package {
            continue;
        }
        if let Some((k, v)) = t.split_once('=') {
            if k.trim() == "name" {
                return Some(unquote(v.trim()).to_string());
            }
        }
    }
    None
}

/// v without one pair of surrounding TOML quotes.
pub fn unquote(v: &str) -> &str {
    let v = v.split(" #").next().unwrap_or(v).trim();
    for q in ['"', '\''] {
        if let Some(inner) = v.strip_prefix(q).and_then(|s| s.strip_suffix(q)) {
            return inner;
        }
    }
    v
}

/// The nearest Cargo.toml at or above dir that names a package: its
/// folder (absolute) and package name.
pub fn nearest_crate(dir: &Path) -> Option<(PathBuf, String)> {
    let abs = dir.canonicalize().ok()?;
    for d in abs.ancestors() {
        let m = d.join("Cargo.toml");
        if !m.is_file() {
            continue;
        }
        if let Some(name) = fs::read_to_string(&m).ok().and_then(|t| package_name(&t)) {
            return Some((d.to_path_buf(), name));
        }
    }
    None
}

/// Whether a folder name can be a Rust module: an ASCII identifier
/// (a non-ASCII `mod` needs `#[path]`).
pub fn is_module_name(name: &str) -> bool {
    let mut cs = name.chars();
    matches!(cs.next(), Some(c) if c.is_ascii_alphabetic() || c == '_')
        && cs.all(|c| c.is_ascii_alphanumeric() || c == '_')
        && name != "_"
}

/// Whether file name n is a test file of toulmin's `Registry::check`.
pub fn is_test_file(n: &str) -> bool {
    n == "tests.rs" || n.ends_with("_test.rs")
}

/// Walks root. std says whether interface.yaml files are collected.
pub fn walk(root: &Path, std: bool) -> Walked {
    let mut w = Walked::default();
    let place = match nearest_crate(root) {
        Some((dir, name)) => {
            let abs = root.canonicalize().unwrap_or_else(|_| root.to_path_buf());
            let ident = name.replace('-', "_");
            if abs == dir {
                Place::CrateRoot(ident)
            } else if let Ok(rel) = abs.strip_prefix(dir.join("src")) {
                let mods = rel
                    .iter()
                    .map(|s| s.to_string_lossy().to_string())
                    .collect();
                Place::Src(ident, mods)
            } else {
                Place::Loose(Vec::new())
            }
        }
        None => Place::Loose(Vec::new()),
    };
    walk_dir(root, place, std, &mut w);
    w
}

fn crate_ident(dir: &Path) -> Option<(String, String)> {
    let text = fs::read_to_string(dir.join("Cargo.toml")).ok()?;
    let name = package_name(&text)?;
    Some((name.replace('-', "_"), text))
}

fn walk_dir(dir: &Path, mut place: Place, std: bool, w: &mut Walked) {
    if matches!(place, Place::Loose(_) | Place::Other) {
        if let Some((ident, _)) = crate_ident(dir) {
            place = Place::CrateRoot(ident);
        }
    }
    if let Place::CrateRoot(ident) = &place {
        let m = dir.join("Cargo.toml");
        match fs::read_to_string(&m) {
            Ok(text) => w.manifests.push(CrateManifest {
                file: show(&m),
                text,
                ident: ident.clone(),
            }),
            Err(e) => w
                .diags
                .push(Diagnostic::new(&show(&m), 0, 0, codes::READ, e.to_string())),
        }
    }
    let mut entries: Vec<(String, PathBuf)> = match fs::read_dir(dir) {
        Ok(rd) => rd
            .filter_map(|e| e.ok())
            .map(|e| (e.file_name().to_string_lossy().to_string(), e.path()))
            .collect(),
        Err(e) => {
            w.diags.push(Diagnostic::new(
                &show(dir),
                0,
                0,
                codes::READ,
                e.to_string(),
            ));
            return;
        }
    };
    entries.sort();
    let reads = matches!(place, Place::Loose(_) | Place::Src(..));
    let mut files = Vec::new();
    for (name, p) in entries {
        if name.starts_with('.') {
            continue;
        }
        if p.is_dir() {
            if let Some(next) = sub_place(&place, &name, &p, w) {
                walk_dir(&p, next, std, w);
            }
        } else if std && name == INTERFACE_FILE {
            w.interfaces.push(p);
        } else if reads && name.ends_with(".rs") && !is_test_file(&name) {
            files.push(p);
        }
    }
    if files.is_empty() {
        return;
    }
    let (krate, rel) = match place {
        Place::Src(k, mods) => (Some((k, mods)), Vec::new()),
        Place::Loose(rel) => (None, rel),
        _ => unreachable!("only Loose and Src folders read .rs files"),
    };
    let has = |n: &str| files.iter().any(|f| f.file_name().is_some_and(|f| f == n));
    let binary_root =
        matches!(&krate, Some((_, m)) if m.is_empty()) && has("main.rs") && !has("lib.rs");
    let pkg = PkgDir {
        files,
        krate,
        binary_root,
    };
    w.packages.push((pkg, rel));
}

/// The place of sub-folder name (path p) of a folder at place, or None
/// when it is not read. A folder below `src/` that cannot be a module is
/// TSP-006 and not read.
fn sub_place(place: &Place, name: &str, p: &Path, w: &mut Walked) -> Option<Place> {
    if SKIPPED_DIRS.contains(&name) {
        return None;
    }
    match place {
        Place::CrateRoot(ident) if name == "src" => Some(Place::Src(ident.clone(), Vec::new())),
        Place::CrateRoot(_) | Place::Other => Some(Place::Other),
        Place::Src(_, mods) if mods.is_empty() && name == "bin" => None,
        Place::Src(_, _) if !is_module_name(name) => {
            w.diags.push(Diagnostic::new(
                &show(p),
                0,
                0,
                codes::FOLDER_NAME,
                format!("folder name {name} is not a Rust module name (an ASCII identifier: letters, digits and _, not starting with a digit)"),
            ));
            None
        }
        Place::Src(k, mods) => {
            let mut m = mods.clone();
            m.push(name.to_string());
            Some(Place::Src(k.clone(), m))
        }
        Place::Loose(rel) => {
            let mut r = rel.clone();
            r.push(name.to_string());
            Some(Place::Loose(r))
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn package_name_reads_the_package_section_only() {
        let m = "[workspace]\nname = \"no\"\n[package]\nversion = \"1\"\nname = \"tangostd\" # std\n[dependencies]\nname = \"x\"\n";
        assert_eq!(package_name(m).as_deref(), Some("tangostd"));
        assert_eq!(package_name("[workspace]\nmembers = []\n"), None);
        assert_eq!(
            package_name("[package]\nname = 'my-crate'\n").as_deref(),
            Some("my-crate")
        );
    }

    #[test]
    fn module_names_are_ascii_identifiers() {
        for (n, want) in [
            ("approve", true),
            ("_private", true),
            ("a1_b", true),
            ("my-mod", false),
            ("1st", false),
            ("my pay", false),
            ("결재", false),
            ("_", false),
        ] {
            assert_eq!(is_module_name(n), want, "{n}");
        }
    }

    #[test]
    fn show_drops_leading_dot_slash() {
        assert_eq!(show(Path::new("./src/a.rs")), "src/a.rs");
        assert_eq!(show(Path::new(".")), ".");
        assert_eq!(show(Path::new("/x/src")), "/x/src");
    }

    #[test]
    fn test_files_follow_registry_check() {
        assert!(is_test_file("tests.rs"));
        assert!(is_test_file("fake_http_test.rs"));
        assert!(!is_test_file("mod.rs"));
    }
}
