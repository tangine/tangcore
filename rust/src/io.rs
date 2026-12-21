//! The target rules: custom code does no I/O (TSV-011); tangstd does not
//! reach a database (TSV-012) nor declare one in interface.yaml (TSV-013).

use std::collections::{HashMap, HashSet};
use std::sync::LazyLock;

use regex::Regex;

use crate::codes;
use crate::diag::Diagnostic;
use crate::paths::PathUse;
use crate::source::offset_pos;

/// SQL database crates, as tangstd/rust/tests/no_db.rs lists them (Go
/// database/sql, pgx, lib/pq).
pub const DB_CRATES: &[&str] = &[
    "sqlx",
    "postgres",
    "tokio_postgres",
    "deadpool_postgres",
    "bb8_postgres",
    "r2d2_postgres",
    "diesel",
    "rusqlite",
    "libsqlite3_sys",
    "sea_orm",
    "mysql",
    "mysql_async",
    "pq_sys",
    "odbc_api",
];

/// Whether path (`a::b`, a Cargo name with `-`) is a database crate or
/// below one, matched by `::` steps (no_db.rs `is_db_import`).
pub fn is_db_import(path: &str) -> bool {
    let path = path.replace('-', "_");
    DB_CRATES
        .iter()
        .any(|c| path == *c || path.starts_with(&format!("{c}::")))
}

/// Paths a custom function may not name, each with the paths below it
/// (TSV-011): files, sockets and processes of std and the async runtimes,
/// HTTP, gRPC, mail, Redis and S3 clients. Database crates (DB_CRATES)
/// and the AWS SDK crates (`aws_sdk_*`, `aws_config`, `rusoto_*`) too.
/// The address values of std::net (IpAddr and the like) stay allowed, as
/// Go's net.IP does; its sockets do not.
const IO_PATHS: &[&str] = &[
    "std::fs",
    "std::net::TcpStream",
    "std::net::TcpListener",
    "std::net::UdpSocket",
    "std::net::ToSocketAddrs",
    "std::os::unix::fs",
    "std::os::unix::net",
    "std::process::Command",
    "std::process::Child",
    "std::process::Stdio",
    "tokio::fs",
    "tokio::net",
    "tokio::process",
    "async_std::fs",
    "async_std::net",
    "async_std::process",
    "reqwest",
    "ureq",
    "hyper",
    "isahc",
    "surf",
    "curl",
    "attohttpc",
    "tonic",
    "grpcio",
    "lettre",
    "redis",
    "fred",
    "s3",
    "aws_config",
];

/// The banned path segs name (TSV-011): its IO_PATHS entry, or its crate.
pub fn io_path(segs: &[String]) -> Option<String> {
    let joined = segs.join("::");
    if let Some(p) = IO_PATHS
        .iter()
        .find(|p| joined == **p || joined.starts_with(&format!("{p}::")))
    {
        return Some(p.to_string());
    }
    let root = segs.first()?;
    (root.starts_with("aws_sdk_") || root.starts_with("rusoto_") || is_db_import(root))
        .then(|| root.clone())
}

/// The way out every TSV-011 message ends with.
const IO_ROUTE: &str = "a custom function only computes on the values it receives: read and write the database through a model, call an external API through a yongl import client, and use files, sessions, caches and the like through tangstd functions, all called from TANGDOWN";

/// The way out every TSV-012 and TSV-013 message ends with.
const DB_ROUTE: &str = "tangstd does not access a database: the database belongs to yongol models called by TANGDOWN documents";

/// TSV-011 at the first use of each banned path in each file of the
/// module folder pkg.
pub fn io_diags(pkg: &str, file: &str, uses: &[PathUse]) -> Vec<Diagnostic> {
    let mut seen = HashSet::new();
    let mut diags = Vec::new();
    for u in uses {
        let Some(p) = io_path(&u.segs) else { continue };
        if seen.insert(p.clone()) {
            diags.push(Diagnostic::new(
                file,
                u.line,
                u.col,
                codes::IO,
                format!(
                    "{pkg} uses {p}, which does database, network, process or file I/O; {IO_ROUTE}"
                ),
            ));
        }
    }
    diags
}

/// An import of a module folder for TSV-012: a database crate, or another
/// module folder of the run (by index).
#[derive(Debug, Clone)]
pub struct Import {
    pub name: String,
    pub pkg: Option<usize>,
    pub file: String,
    pub line: usize,
    pub col: usize,
}

/// The chain from module folder p to the first database crate it reaches
/// through the module folders of the run (Go `dbImportChain`).
fn db_chain(
    p: usize,
    names: &[String],
    imports: &[Vec<Import>],
    seen: &mut HashSet<usize>,
) -> Option<Vec<String>> {
    if !seen.insert(p) {
        return None;
    }
    for imp in &imports[p] {
        match imp.pkg {
            None => return Some(vec![names[p].clone(), imp.name.clone()]),
            Some(q) => {
                if let Some(mut chain) = db_chain(q, names, imports, seen) {
                    chain.insert(0, names[p].clone());
                    return Some(chain);
                }
            }
        }
    }
    None
}

/// TSV-012 at every import that is a database crate or a module folder of
/// the run reaching one (Go `dbImportDiags`); names[i] is the path of
/// module folder i, imports[i] its imports.
pub fn db_import_diags(names: &[String], imports: &[Vec<Import>]) -> Vec<Diagnostic> {
    let mut diags = Vec::new();
    for (p, imps) in imports.iter().enumerate() {
        for imp in imps {
            let chain = match imp.pkg {
                None => Some(vec![names[p].clone(), imp.name.clone()]),
                Some(q) => db_chain(q, names, imports, &mut HashSet::new()).map(|mut c| {
                    c.insert(0, names[p].clone());
                    c
                }),
            };
            let Some(chain) = chain else { continue };
            diags.push(Diagnostic::new(
                &imp.file,
                imp.line,
                imp.col,
                codes::DB_IMPORT,
                format!(
                    "{} imports \"{}\", which accesses a database ({}); {DB_ROUTE}",
                    names[p],
                    imp.name,
                    chain.join(" → ")
                ),
            ));
        }
    }
    diags
}

/// The dependencies of a Cargo.toml that count as imports of its crate
/// (no_db.rs: `[dependencies]` and `[target.*.dependencies]`, also as
/// `[dependencies.NAME]` tables): name as written, and the crate a
/// `package = "..."` key renames, each with its line and byte column.
pub fn cargo_deps(manifest: &str) -> Vec<(String, usize, usize)> {
    let mut out = Vec::new();
    let mut in_deps = false;
    let mut table_dep = false;
    for (i, line) in manifest.lines().enumerate() {
        let t = line.trim();
        let indent = line.len() - line.trim_start().len();
        if let Some(h) = t.strip_prefix('[') {
            let h = h.split(']').next().unwrap_or("").trim();
            let deps = |s: &str| {
                s == "dependencies" || s.starts_with("target.") && s.ends_with(".dependencies")
            };
            in_deps = deps(h);
            table_dep = false;
            if let Some((sec, name)) = h.rsplit_once('.') {
                if deps(sec) {
                    let name = crate::walk::unquote(name);
                    let col = line.find(name).unwrap_or(indent) + 1;
                    out.push((name.to_string(), i + 1, col));
                    table_dep = true;
                }
            }
            continue;
        }
        let Some((k, v)) = t.split_once('=') else {
            continue;
        };
        let k = k.trim();
        if in_deps {
            out.push((crate::walk::unquote(k).to_string(), i + 1, indent + 1));
        }
        if in_deps || table_dep {
            let pkg = if table_dep && k == "package" {
                Some(crate::walk::unquote(v.trim()))
            } else {
                v.split_once("package")
                    .and_then(|(_, r)| r.trim_start().strip_prefix('='))
                    .map(|r| {
                        let r = r.trim_start();
                        let end = r[1..].find(['"', '\'']).map_or(r.len(), |e| e + 2);
                        crate::walk::unquote(&r[..end.min(r.len())])
                    })
            };
            if let Some(p) = pkg {
                let col = line.find(p).unwrap_or(indent) + 1;
                out.push((p.to_string(), i + 1, col));
            }
        }
    }
    out
}

/// TSV-012 at every database crate a Cargo.toml depends on.
pub fn cargo_db_diags(file: &str, krate: &str, manifest: &str) -> Vec<Diagnostic> {
    cargo_deps(manifest)
        .into_iter()
        .filter(|(n, ..)| is_db_import(n))
        .map(|(n, line, col)| {
            Diagnostic::new(
                file,
                line,
                col,
                codes::DB_IMPORT,
                format!("{krate} imports \"{n}\" (a Cargo.toml dependency), which accesses a database ({krate} → {n}); {DB_ROUTE}"),
            )
        })
        .collect()
}

/// A sign of a database contract in interface.yaml and what it shows (Go
/// `dbContractSigns`; `\b` is ASCII as in Go).
static DB_CONTRACT_SIGNS: LazyLock<Vec<(Regex, &'static str)>> = LazyLock::new(|| {
    [
        (r"(?m)^\s*-?\s*query:", "a SQL port (ports[].query)"),
        (r"(?m)^\s*canonical_(ddl|queries):", "canonical_ddl or canonical_queries"),
        (r"(?i)(?-u:\b)(create|alter|drop)\s+(table|index)(?-u:\b)", "a DDL statement"),
        (
            r"(?i)(?-u:\b)insert\s+into(?-u:\b)|(?-u:\b)delete\s+from(?-u:\b)|(?-u:\b)update\s+\w+\s+set(?-u:\b)|(?-u:\b)select(?-u:\b).+?(?-u:\b)from(?-u:\b)",
            "a SQL query statement",
        ),
        (r"(?i)postgres", "a postgres implementation contract"),
    ]
    .into_iter()
    .map(|(re, why)| (Regex::new(re).expect("valid regex"), why))
    .collect()
});

/// TSV-013 once for every sign the interface.yaml text src shows, at its
/// first match, in sign order.
pub fn db_contract(file: &str, src: &str) -> Vec<Diagnostic> {
    DB_CONTRACT_SIGNS
        .iter()
        .filter_map(|(re, why)| {
            let m = re.find(src)?;
            let (line, col) = offset_pos(src, m.start());
            Some(Diagnostic::new(
                file,
                line,
                col,
                codes::DB_CONTRACT,
                format!("interface.yaml declares {why}, making an injected store a database; {DB_ROUTE}"),
            ))
        })
        .collect()
}

/// Resolves the path segs named in a file of module `module` (below the
/// crate's `src/`) to a module folder of the same crate: crate::, self::,
/// super:: or a child module of the file. pkgs maps module paths to
/// module folders. None for an outside crate or std.
pub fn resolve(
    segs: &[String],
    module: &[String],
    own: &[String],
    pkgs: &HashMap<Vec<String>, usize>,
) -> Option<usize> {
    let abs: Vec<String> = match segs[0].as_str() {
        "crate" => segs[1..].to_vec(),
        "self" => module.iter().chain(&segs[1..]).cloned().collect(),
        "super" => {
            let ups = segs.iter().take_while(|s| *s == "super").count();
            let base = module.len().checked_sub(ups)?;
            module[..base].iter().chain(&segs[ups..]).cloned().collect()
        }
        _ => {
            let abs: Vec<String> = module.iter().chain(segs).cloned().collect();
            let k = (0..=abs.len())
                .rev()
                .find(|k| pkgs.contains_key(&abs[..*k]))?;
            if k <= own.len() {
                return None;
            }
            abs
        }
    };
    let k = (0..=abs.len())
        .rev()
        .find(|k| pkgs.contains_key(&abs[..*k]))?;
    Some(pkgs[&abs[..k]])
}

#[cfg(test)]
mod tests {
    use super::*;

    fn segs(p: &str) -> Vec<String> {
        p.split("::").map(String::from).collect()
    }

    #[test]
    fn db_import_follows_no_db_rs() {
        for (p, want) in [
            ("sqlx", true),
            ("sqlx::postgres", true),
            ("tokio-postgres", true),
            ("postgres::Client", true),
            ("diesel", true),
            ("rusqlite", true),
            ("sea_orm", true),
            ("postgres_types", false),
            ("sqlxx", false),
            ("serde_json", false),
        ] {
            assert_eq!(is_db_import(p), want, "{p}");
        }
    }

    #[test]
    fn io_paths() {
        for (p, want) in [
            ("std::fs", Some("std::fs")),
            ("std::fs::read_to_string", Some("std::fs")),
            ("std::process::Command::new", Some("std::process::Command")),
            ("std::process::exit", None),
            ("std::fsx", None),
            ("std::net::IpAddr", None),
            ("std::net::TcpStream::connect", Some("std::net::TcpStream")),
            ("reqwest::blocking::get", Some("reqwest")),
            ("aws_sdk_s3::Client", Some("aws_sdk_s3")),
            ("sqlx::query", Some("sqlx")),
            ("std::collections::HashMap", None),
            ("serde_json::Value", None),
        ] {
            assert_eq!(io_path(&segs(p)).as_deref(), want, "{p}");
        }
    }

    #[test]
    fn cargo_deps_cover_every_form() {
        let m = "[package]\nname = \"x\"\n[dependencies]\nsqlx = \"0.8\"\n\"serde\" = { version = \"1\" }\ndb = { package = \"tokio-postgres\", version = \"0.7\" }\n[dev-dependencies]\nrusqlite = \"1\"\n[target.'cfg(unix)'.dependencies]\ndiesel = \"2\"\n[dependencies.mysql]\nversion = \"25\"\n[dependencies.store]\npackage = \"sea-orm\"\n";
        let names: Vec<String> = cargo_deps(m)
            .into_iter()
            .map(|(n, l, c)| format!("{n}@{l}:{c}"))
            .collect();
        assert_eq!(
            names,
            [
                "sqlx@4:1",
                "serde@5:1",
                "db@6:1",
                "tokio-postgres@6:19",
                "diesel@10:1",
                "mysql@11:15",
                "store@13:15",
                "sea-orm@14:12"
            ]
        );
    }

    #[test]
    fn db_contract_signs() {
        let src = "ports:\n  - name: get\n    query: SELECT id FROM users\nimpl: Postgres\n";
        let got: Vec<String> = db_contract("i.yaml", src)
            .iter()
            .map(|d| format!("{}:{}", d.line, d.col))
            .collect();
        assert_eq!(got, ["3:1", "3:12", "4:7"]);
        assert!(db_contract("i.yaml", "ports:\n  - name: get\n    in: key\n").is_empty());
        assert_eq!(
            db_contract("i.yaml", "설명: 고객select목록from표\n").len(),
            1
        );
    }

    #[test]
    fn chain_goes_through_module_folders() {
        let names = vec!["c::a".to_string(), "c::b".to_string(), "c::d".to_string()];
        let imp = |name: &str, pkg| Import {
            name: name.into(),
            pkg,
            file: "f".into(),
            line: 1,
            col: 1,
        };
        let imports = vec![
            vec![imp("c::b", Some(1))],
            vec![imp("sqlx", None)],
            vec![imp("c::a", Some(0))],
        ];
        let msgs: Vec<String> = db_import_diags(&names, &imports)
            .into_iter()
            .map(|d| d.message)
            .collect();
        assert_eq!(msgs.len(), 3);
        assert!(msgs[0].contains("(c::a → c::b → sqlx)"), "{}", msgs[0]);
        assert!(
            msgs[2].contains("(c::d → c::a → c::b → sqlx)"),
            "{}",
            msgs[2]
        );
    }

    #[test]
    fn resolve_crate_self_super_and_children() {
        let pkgs: HashMap<Vec<String>, usize> =
            [(vec![], 0), (segs("a"), 1), (segs("a::b"), 2)].into();
        let own_a = segs("a");
        let file_a = segs("a::x");
        assert_eq!(
            resolve(&segs("crate::a::b::f"), &file_a, &own_a, &pkgs),
            Some(2)
        );
        assert_eq!(resolve(&segs("super::y"), &file_a, &own_a, &pkgs), Some(1));
        assert_eq!(
            resolve(&segs("super::super::g"), &file_a, &own_a, &pkgs),
            Some(0)
        );
        assert_eq!(resolve(&segs("b::f"), &own_a, &own_a, &pkgs), Some(2));
        assert_eq!(resolve(&segs("sqlx::query"), &file_a, &own_a, &pkgs), None);
    }
}
