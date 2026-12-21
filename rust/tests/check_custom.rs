//! `tangdown check custom` end to end: a violation example for every code
//! emitted, clean examples without diagnostics, the output form, the
//! order and the exit status (as go/pkg/custom and the Go CLI tests do).

use std::collections::hash_map::DefaultHasher;
use std::collections::BTreeMap;
use std::fs;
use std::hash::{Hash, Hasher};
use std::path::{Path, PathBuf};
use std::process::Command;

/// Writes files (path → text) under a folder of the target tmp dir named
/// after the test and the content, and returns it.
fn tree(name: &str, files: &BTreeMap<String, String>) -> PathBuf {
    let mut h = DefaultHasher::new();
    files.hash(&mut h);
    let dir = Path::new(env!("CARGO_TARGET_TMPDIR")).join(format!("{name}-{:x}", h.finish()));
    for (p, text) in files {
        let f = dir.join(p);
        fs::create_dir_all(f.parent().unwrap()).unwrap();
        fs::write(f, text).unwrap();
    }
    fs::create_dir_all(&dir).unwrap();
    dir
}

/// Runs tangdown with args; exit status, stdout, stderr.
fn tangdown(args: &[&str]) -> (i32, String, String) {
    let out = Command::new(env!("CARGO_BIN_EXE_tangdown"))
        .args(args)
        .output()
        .unwrap();
    (
        out.status.code().unwrap(),
        String::from_utf8(out.stdout).unwrap(),
        String::from_utf8(out.stderr).unwrap(),
    )
}

/// Runs `check custom` on dir; exit status and the stdout lines with dir/
/// taken off the file paths.
fn check(dir: &Path) -> (i32, Vec<String>) {
    let d = dir.to_str().unwrap();
    let (code, out, _) = tangdown(&["check", "custom", d]);
    let lines = out
        .lines()
        .map(|l| l.replace(&format!("{d}/"), ""))
        .collect();
    (code, lines)
}

const HEAD: &str = "use std::any::Any;
use std::collections::BTreeMap;
use std::error::Error;
use std::rc::Rc;
use std::sync::LazyLock;

use tangine::{Context, Func, FuncEntry, Registry, Spec};
";

const RULE: &str = "(_ctx: &dyn Context, _specs: &[Rc<dyn Spec>]) -> Result<(f64, Option<Rc<dyn Any>>), Box<dyn Error>> {
    Ok((1.0, None))
}
";

const DO: &str = "(_ctx: &dyn Context, _specs: &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>> {
    Ok(())
}
";

/// FUNCS with the given array elements.
fn funcs(elems: &str) -> String {
    format!("pub static FUNCS: LazyLock<Registry> = LazyLock::new(|| {{\n    Registry(BTreeMap::from([\n{elems}    ]))\n}});\n")
}

/// The clean FUNCS of the pay module: IsSmall (rule), SetLimit (do).
fn pay_funcs() -> String {
    funcs(
        "        (\"IsSmall\", FuncEntry { func: Func::Rule(is_small), usage: \"\\nin:\\n  amount: int\\n\" }),
        (\"SetLimit\", FuncEntry { func: Func::Do(set_limit), usage: \"\\nin:\\n  amount: int\\nout:\\n  limit: int\\n\" }),
",
    )
}

/// A clean custom crate `pay` with the module pay, then the files of
/// changes put over it (an empty text leaves a file out).
fn pay_crate(name: &str, changes: &[(&str, &str)]) -> PathBuf {
    let mut files: BTreeMap<String, String> = BTreeMap::new();
    files.insert(
        "Cargo.toml".into(),
        "[package]\nname = \"pay\"\nversion = \"0.1.0\"\nedition = \"2021\"\n".into(),
    );
    files.insert("src/lib.rs".into(), "pub mod pay;\n".into());
    files.insert(
        "src/pay/mod.rs".into(),
        format!(
            "{HEAD}\nmod rules;\npub use rules::{{is_small, set_limit}};\n\n{}",
            pay_funcs()
        ),
    );
    files.insert(
        "src/pay/rules.rs".into(),
        format!(
            "{HEAD}\npub fn is_small{RULE}\npub fn set_limit{DO}\npub fn helper(x: i32) -> i32 {{\n    x\n}}\n\n#[cfg(test)]\nmod tests {{\n    use std::fs;\n    pub fn read() {{\n        let _ = fs::read(\"x\");\n    }}\n}}\n"
        ),
    );
    files.insert(
        "src/pay/tests.rs".into(),
        "use std::fs;\npub fn broken( {\n".into(),
    );
    files.insert("src/pay/fake_test.rs".into(), "use reqwest::get;\n".into());
    files.insert("tests/it.rs".into(), "use std::fs;\nfn main( {\n".into());
    files.insert("target/x.rs".into(), "fn (\n".into());
    files.insert("README.md".into(), "# pay\n".into());
    for (p, text) in changes {
        if text.is_empty() {
            files.remove(*p);
        } else {
            files.insert(p.to_string(), text.to_string());
        }
    }
    tree(name, &files)
}

/// The pay crate turned into tangstd (std target).
fn std_crate(name: &str, changes: &[(&str, &str)]) -> PathBuf {
    let mut all = vec![(
        "Cargo.toml",
        "[package]\nname = \"tangstd\"\nversion = \"0.10.0\"\n\n[dependencies]\nureq = \"3\"\ntangine = { path = \"../tangine\" }\n\n[dev-dependencies]\nrusqlite = \"0.37\"\n",
    )];
    all.extend_from_slice(changes);
    pay_crate(name, &all)
}

fn codes(lines: &[String]) -> Vec<String> {
    lines
        .iter()
        .filter_map(|l| {
            l.split(": ")
                .nth(1)
                .map(|c| c.split(' ').next().unwrap().to_string())
        })
        .collect()
}

#[test]
fn clean_custom_crate_gives_nothing() {
    let dir = pay_crate("clean-custom", &[]);
    let (code, out, err) = tangdown(&["check", "custom", dir.to_str().unwrap()]);
    assert_eq!(
        (code, out.as_str(), err.as_str()),
        (0, "check 0, lint 0\n", "")
    );
}

#[test]
fn clean_std_crate_gives_nothing() {
    let dir = std_crate(
        "clean-std",
        &[
            ("src/pay/interface.yaml", "ports:\n  - name: get\n    in: key\n    out: value\n"),
            ("src/pay/io.rs", "use std::fs;\npub fn read() -> Vec<u8> {\n    fs::read(\"x\").unwrap_or_default()\n}\n"),
        ],
    );
    assert_eq!(check(&dir), (0, vec!["check 0, lint 0".to_string()]));
}

#[test]
fn clean_loose_folder_gives_nothing() {
    let mut files = BTreeMap::new();
    files.insert(
        "pay/mod.rs".to_string(),
        format!(
            "{HEAD}\n{}\npub fn is_small{RULE}\npub fn set_limit{DO}",
            pay_funcs()
        ),
    );
    files.insert("empty/mod.rs".to_string(), format!("{HEAD}\npub static FUNCS: LazyLock<Registry> = LazyLock::new(|| Registry(BTreeMap::new()));\n"));
    files.insert("my-notes/x.rs".to_string(), "pub fn x() {}\n".to_string());
    let dir = tree("clean-loose", &files);
    assert_eq!(check(&dir), (0, vec!["check 0, lint 0".to_string()]));
}

#[test]
fn tsp_001_unreadable_file() {
    let dir = pay_crate("tsp001", &[]);
    let link = dir.join("src/pay/gone.rs");
    if fs::symlink_metadata(&link).is_err() {
        std::os::unix::fs::symlink(dir.join("src/pay/missing.rs"), &link).unwrap();
    }
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    assert_eq!(codes(&lines), ["TSP-001"]);
    assert!(
        lines[0].starts_with("src/pay/gone.rs:0:0: TSP-001 [check]: No such file"),
        "{lines:?}"
    );
}

#[test]
fn tsp_002_syntax_error() {
    let dir = pay_crate(
        "tsp002",
        &[(
            "src/pay/bad.rs",
            "pub fn amount(cents: i64) -> i64 {\n    cents / 100\n",
        )],
    );
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    assert_eq!(codes(&lines), ["TSP-002"]);
    assert!(lines[0].starts_with("src/pay/bad.rs:"), "{lines:?}");
}

#[test]
fn tsp_006_folder_name() {
    let dir = pay_crate("tsp006", &[("src/my-pay/mod.rs", "pub fn x() {}\n")]);
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    assert_eq!(lines[0], "src/my-pay:0:0: TSP-006 [check]: folder name my-pay is not a Rust module name (an ASCII identifier: letters, digits and _, not starting with a digit)");
    assert_eq!(lines.len(), 2);
}

#[test]
fn tsv_003_binary_crate() {
    let dir = pay_crate(
        "tsv003",
        &[
            ("src/lib.rs", ""),
            ("src/main.rs", "mod pay;\n\nfn main() {}\n"),
        ],
    );
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    assert_eq!(lines[0], "src/main.rs:3:4: TSV-003 [check]: pay is a binary crate (src/main.rs without src/lib.rs), which cannot be imported, so its host functions can never be called");
    let lib = pay_crate("tsv003-good", &[("src/main.rs", "fn main() {}\n")]);
    assert_eq!(check(&lib).0, 0);
}

#[test]
fn tsv_006_duplicate() {
    let dir = pay_crate(
        "tsv006",
        &[("src/pay/more.rs", &format!("{HEAD}\npub fn is_small{RULE}"))],
    );
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    assert_eq!(codes(&lines), ["TSV-006"]);
    // check() takes the folder off every path, the one in the message too.
    assert_eq!(lines[0], "src/pay/rules.rs:9:8: TSV-006 [check]: is_small is declared again in pay::pay; first declared at src/pay/more.rs:9:8");
}

#[test]
fn tsv_007_funcs_literal() {
    let cases = [
        (
            "pub static FUNCS: LazyLock<Registry> = LazyLock::new(make);\n",
            "FUNCS in pay::pay is not initialized with LazyLock::new(|| Registry(BTreeMap::from([...]))), so its entries cannot be read",
        ),
        (
            "pub static FUNCS: LazyLock<Registry> = LazyLock::new(|| Registry(BTreeMap::from([ENTRY])));\n",
            "FUNCS entry in pay::pay is not keyed by a string literal ((\"Name\", FuncEntry { func: Func::Rule(name), usage: \"...\" }))",
        ),
        (
            "pub static FUNCS: LazyLock<Registry> = LazyLock::new(|| Registry(BTreeMap::from([(\"IsSmall\", entry())])));\n",
            "FUNCS entry IsSmall is not a FuncEntry literal FuncEntry { func: Func::Rule(name), usage: \"...\" }",
        ),
        (
            "pub static FUNCS: LazyLock<Registry> = LazyLock::new(|| Registry(BTreeMap::from([(\"IsSmall\", FuncEntry { func: Func::Rule(is_small), usage: USAGE })])));\n",
            "FUNCS entry IsSmall has a usage that is not a string literal",
        ),
        (
            "pub static FUNCS: LazyLock<Registry> = LazyLock::new(|| Registry(BTreeMap::from([(\"IsSmall\", FuncEntry { func: Func::Rule(is_small), usage: \"\", doc: \"\" })])));\n",
            "FUNCS entry IsSmall has the unknown field doc; a FuncEntry has func and usage",
        ),
    ];
    for (i, (decl, msg)) in cases.iter().enumerate() {
        let body = format!("{HEAD}\nmod rules;\npub use rules::{{is_small, set_limit}};\n\n{decl}");
        let dir = pay_crate(&format!("tsv007-{i}"), &[("src/pay/mod.rs", &body)]);
        let (code, lines) = check(&dir);
        assert_eq!(code, 1);
        assert!(
            lines
                .iter()
                .any(|l| l.contains(&format!("TSV-007 [check]: {msg}"))),
            "{i}: {lines:?}"
        );
        let tsv010 = codes(&lines).iter().filter(|c| *c == "TSV-010").count();
        // Unknown names (TSV-007 on FUNCS or a key) leave TSV-010 out.
        assert_eq!(
            tsv010,
            if i == 0 || i == 1 { 0 } else { 1 },
            "{i}: {lines:?}"
        );
    }
}

#[test]
fn tsv_008_funcs_entry() {
    let rules = format!(
        "{HEAD}\npub fn is_small{RULE}\npub fn set_limit{DO}\nfn is_private{RULE}\npub fn is_generic<T>{RULE}\npub fn get_value(_ctx: &dyn Context, _specs: &[Rc<dyn Spec>]) -> Result<Option<Rc<dyn Any>>, Box<dyn Error>> {{\n    Ok(None)\n}}\npub fn helper(x: i32) -> i32 {{\n    x\n}}\n"
    );
    let cases = [
        ("(\"IsSmall\", FuncEntry { usage: \"\" })", "FUNCS entry IsSmall has no func"),
        ("(\"IsSmall\", FuncEntry { func: rule(is_small), usage: \"\" })", "FUNCS entry IsSmall has a func that is not Func::Rule(name) or Func::Do(name) with the name of a function of this module"),
        ("(\"isSmall\", FuncEntry { func: Func::Rule(is_small), usage: \"\" })", "FUNCS entry isSmall has the key isSmall; a key is the PascalCase name whose snake_case is the function name"),
        ("(\"IsLarge\", FuncEntry { func: Func::Rule(is_small), usage: \"\" })", "FUNCS entry IsLarge has Func::Rule(is_small); the function name must be the snake_case of the key, is_large"),
        ("(\"IsMissing\", FuncEntry { func: Func::Rule(is_missing), usage: \"\" })", "FUNCS entry IsMissing has Func::Rule(is_missing), which is not a function declared in this module folder"),
        ("(\"IsPrivate\", FuncEntry { func: Func::Rule(is_private), usage: \"\" })", "FUNCS entry IsPrivate has Func::Rule(is_private), which is not pub"),
        ("(\"IsGeneric\", FuncEntry { func: Func::Rule(is_generic), usage: \"\" })", "FUNCS entry IsGeneric has Func::Rule(is_generic), which has generic parameters; a rule or do function is not generic"),
        ("(\"GetValue\", FuncEntry { func: Func::Do(get_value), usage: \"\" })", "FUNCS entry GetValue has Func::Do(get_value), which has the deprecated value signature"),
        ("(\"Helper\", FuncEntry { func: Func::Do(helper), usage: \"\" })", "FUNCS entry Helper has Func::Do(helper), which is neither a rule fn(&dyn Context, &[Rc<dyn Spec>])"),
        ("(\"SetLimit\", FuncEntry { func: Func::Rule(set_limit), usage: \"\" })", "FUNCS entry SetLimit has Func::Rule(set_limit), but set_limit has the do signature"),
    ];
    for (i, (entry, msg)) in cases.iter().enumerate() {
        let elems = format!("        (\"IsSmall\", FuncEntry {{ func: Func::Rule(is_small), usage: \"\" }}),\n        (\"SetLimit\", FuncEntry {{ func: Func::Do(set_limit), usage: \"\" }}),\n        {entry},\n");
        let body = format!("{HEAD}\nmod rules;\npub use rules::*;\n\n{}", funcs(&elems));
        let dir = pay_crate(
            &format!("tsv008-{i}"),
            &[("src/pay/mod.rs", &body), ("src/pay/rules.rs", &rules)],
        );
        let (code, lines) = check(&dir);
        assert_eq!(code, 1);
        assert!(
            lines
                .iter()
                .any(|l| l.contains(&format!("TSV-008 [check]: {msg}"))),
            "{i}: {lines:?}"
        );
    }
}

#[test]
fn tsv_009_funcs_usage() {
    let cases = [
        (
            "\"\\nin:\\n  Amount: int\\n\"",
            "FUNCS entry IsSmall has an invalid usage: ",
        ),
        (
            "\"\\nin:\\n  amount: int\\nout:\\n  ok: bool\\n\"",
            "FUNCS entry IsSmall has an invalid usage: a rule has no out:",
        ),
        (
            "\"in: [\"",
            "FUNCS entry IsSmall has an invalid usage: usage: ",
        ),
    ];
    for (i, (usage, msg)) in cases.iter().enumerate() {
        let elems = format!("        (\"IsSmall\", FuncEntry {{ func: Func::Rule(is_small), usage: {usage} }}),\n        (\"SetLimit\", FuncEntry {{ func: Func::Do(set_limit), usage: \"\" }}),\n");
        let body = format!(
            "{HEAD}\nmod rules;\npub use rules::{{is_small, set_limit}};\n\n{}",
            funcs(&elems)
        );
        let dir = pay_crate(&format!("tsv009-{i}"), &[("src/pay/mod.rs", &body)]);
        let (code, lines) = check(&dir);
        assert_eq!(code, 1);
        assert_eq!(codes(&lines), ["TSV-009"], "{i}: {lines:?}");
        assert!(lines[0].contains(msg), "{i}: {lines:?}");
    }
}

#[test]
fn tsv_010_unregistered() {
    let body = format!(
        "{HEAD}\nmod rules;\npub use rules::{{is_small, set_limit}};\n\n{}",
        funcs("        (\"IsSmall\", FuncEntry { func: Func::Rule(is_small), usage: \"\" }),\n")
    );
    let dir = pay_crate("tsv010", &[("src/pay/mod.rs", &body)]);
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    assert_eq!(lines[0], "src/pay/rules.rs:13:8: TSV-010 [check]: public do function set_limit is not in FUNCS of pay::pay; TANGDOWN calls only the functions registered there");
    // A module folder without FUNCS registers nothing.
    let no_funcs = pay_crate(
        "tsv010-none",
        &[(
            "src/pay/mod.rs",
            "mod rules;\npub use rules::{is_small, set_limit};\n",
        )],
    );
    assert_eq!(codes(&check(&no_funcs).1), ["TSV-010", "TSV-010"]);
}

#[test]
fn tsv_011_io_in_custom_code() {
    let io = "use std::fs;\nuse std::net::IpAddr;\n\npub fn read() -> Vec<u8> {\n    fs::read(\"x\").unwrap_or_default()\n}\n\npub fn get() {\n    let _ = reqwest::blocking::get(\"http://x\");\n    let _ = std::process::Command::new(\"ls\");\n    let _: Option<IpAddr> = None;\n    println!(\"{:?}\", sqlx::query(\"x\"));\n}\n";
    let dir = pay_crate("tsv011", &[("src/pay/io.rs", io)]);
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    let route = "which does database, network, process or file I/O; a custom function only computes on the values it receives";
    let got: Vec<String> = lines
        .iter()
        .filter(|l| l.contains("TSV-011"))
        .map(|l| l.split(route).next().unwrap().to_string())
        .collect();
    assert_eq!(
        got,
        [
            "src/pay/io.rs:1:5: TSV-011 [check]: pay::pay uses std::fs, ",
            "src/pay/io.rs:9:13: TSV-011 [check]: pay::pay uses reqwest, ",
            "src/pay/io.rs:10:13: TSV-011 [check]: pay::pay uses std::process::Command, ",
            "src/pay/io.rs:12:22: TSV-011 [check]: pay::pay uses sqlx, ",
        ]
    );
    // tangstd may do I/O: TSV-011 is for custom code only.
    let std = std_crate("tsv011-std", &[("src/pay/io.rs", io)]);
    assert!(!codes(&check(&std).1).contains(&"TSV-011".to_string()));
}

#[test]
fn tsv_012_db_import_in_std() {
    let db = "use sqlx::PgPool;\n\npub fn pool() -> Option<PgPool> {\n    None\n}\n";
    let user = "pub fn f() -> bool {\n    crate::db::pool().is_none()\n}\n";
    let dir = std_crate(
        "tsv012",
        &[
            ("Cargo.toml", "[package]\nname = \"tangstd\"\n\n[dependencies]\nsqlx = \"0.8\"\nstore = { package = \"tokio-postgres\", version = \"0.7\" }\n"),
            ("src/lib.rs", "pub mod pay;\npub mod db;\npub mod user;\n"),
            ("src/db/mod.rs", db),
            ("src/user/mod.rs", user),
        ],
    );
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    let route = "; tangstd does not access a database: the database belongs to yongol models called by TANGDOWN documents";
    let got: Vec<String> = lines
        .iter()
        .filter(|l| l.contains("TSV-012"))
        .map(|l| l.replace(route, ""))
        .collect();
    assert_eq!(
        got,
        [
            "Cargo.toml:5:1: TSV-012 [check]: tangstd imports \"sqlx\" (a Cargo.toml dependency), which accesses a database (tangstd → sqlx)",
            "Cargo.toml:6:22: TSV-012 [check]: tangstd imports \"tokio-postgres\" (a Cargo.toml dependency), which accesses a database (tangstd → tokio-postgres)",
            "src/db/mod.rs:1:5: TSV-012 [check]: tangstd::db imports \"sqlx\", which accesses a database (tangstd::db → sqlx)",
            "src/user/mod.rs:2:5: TSV-012 [check]: tangstd::user imports \"tangstd::db\", which accesses a database (tangstd::user → tangstd::db → sqlx)",
        ]
    );
    // Custom code gets TSV-011 for a database crate, never TSV-012.
    let custom = pay_crate("tsv012-custom", &[("src/pay/db.rs", db)]);
    assert_eq!(codes(&check(&custom).1), ["TSV-011"]);
}

#[test]
fn tsv_013_db_contract_in_std() {
    let yaml = "ports:\n  - name: find\n    query: SELECT id FROM users WHERE id = $1\ncanonical_ddl: |\n  CREATE TABLE users (id int)\n# backed by postgres\n";
    let dir = std_crate("tsv013", &[("src/pay/interface.yaml", yaml)]);
    let (code, lines) = check(&dir);
    assert_eq!(code, 1);
    let pos: Vec<String> = lines
        .iter()
        .filter(|l| l.contains("TSV-013"))
        .map(|l| l.split(" TSV").next().unwrap().to_string())
        .collect();
    assert_eq!(
        pos,
        [
            "src/pay/interface.yaml:3:1:",
            "src/pay/interface.yaml:3:12:",
            "src/pay/interface.yaml:4:1:",
            "src/pay/interface.yaml:5:3:",
            "src/pay/interface.yaml:6:13:",
        ]
    );
    assert!(lines[0].ends_with("TSV-013 [check]: interface.yaml declares a SQL port (ports[].query), making an injected store a database; tangstd does not access a database: the database belongs to yongol models called by TANGDOWN documents"));
    // Custom code is not read for database contracts.
    let custom = pay_crate("tsv013-custom", &[("src/pay/interface.yaml", yaml)]);
    assert_eq!(check(&custom).0, 0);
}

#[test]
fn output_is_sorted_with_counts_and_exit_1() {
    let dir = pay_crate(
        "sorted",
        &[
            ("src/b/mod.rs", "use std::fs;\n"),
            ("src/a/x.rs", "fn (\n"),
            (
                "src/a/mod.rs",
                &format!("{HEAD}\npub fn is_late{RULE}\nuse std::fs;\n"),
            ),
        ],
    );
    let d = dir.to_str().unwrap();
    let (code, out, err) = tangdown(&["check", "custom", d]);
    assert_eq!(code, 1);
    assert_eq!(err, format!("{d}: 4 check diagnostics\n"));
    let lines: Vec<String> = out
        .lines()
        .map(|l| l.replace(&format!("{d}/"), ""))
        .collect();
    let heads: Vec<String> = lines
        .iter()
        .map(|l| l.split(": ").take(2).collect::<Vec<_>>().join(": "))
        .collect();
    assert_eq!(
        heads,
        [
            "src/a/mod.rs:9:8: TSV-010 [check]",
            "src/a/mod.rs:13:5: TSV-011 [check]",
            "src/a/x.rs:1:4: TSP-002 [check]",
            "src/b/mod.rs:1:5: TSV-011 [check]",
            "check 4, lint 0"
        ]
    );
}

#[test]
fn std_is_decided_by_the_nearest_cargo_toml() {
    let io = "pub fn read() {\n    let _ = std::fs::read(\"x\");\n}\n";
    let dir = std_crate("std-nearest", &[("src/pay/io.rs", io)]);
    // A module folder of tangstd given directly is still std.
    let (code, _) = check(&dir.join("src/pay"));
    assert_eq!(code, 0);
    let custom = pay_crate("custom-nearest", &[("src/pay/io.rs", io)]);
    assert_eq!(codes(&check(&custom.join("src/pay")).1), ["TSV-011"]);
}

#[test]
fn usage_errors_exit_2() {
    let (code, out, err) = tangdown(&["check", "custom", "a", "b"]);
    assert_eq!((code, out.as_str()), (2, ""));
    assert!(
        err.starts_with("Error: accepts at most 1 arg(s), received 2\nUsage:"),
        "{err}"
    );
    let (code, _, err) = tangdown(&["check", "md", "x.md"]);
    assert_eq!(code, 2);
    assert!(
        err.starts_with("Error: unknown command \"md\" for \"tangdown check\""),
        "{err}"
    );
}

#[test]
fn missing_path_exits_1() {
    let (code, out, err) = tangdown(&["check", "custom", "/no/such/dir"]);
    assert_eq!((code, out.as_str()), (1, ""));
    assert!(err.starts_with("/no/such/dir: "), "{err}");
}

#[test]
fn default_path_is_the_current_folder() {
    let dir = pay_crate("default-path", &[]);
    let out = Command::new(env!("CARGO_BIN_EXE_tangdown"))
        .args(["check", "custom"])
        .current_dir(&dir)
        .output()
        .unwrap();
    assert_eq!(out.status.code(), Some(0));
    assert_eq!(String::from_utf8(out.stdout).unwrap(), "check 0, lint 0\n");
    let bad = pay_crate("default-path-bad", &[("src/pay/io.rs", "use std::fs;\n")]);
    let out = Command::new(env!("CARGO_BIN_EXE_tangdown"))
        .args(["check", "custom"])
        .current_dir(&bad)
        .output()
        .unwrap();
    assert!(String::from_utf8(out.stdout)
        .unwrap()
        .starts_with("src/pay/io.rs:1:5: TSV-011 [check]: "));
    assert_eq!(
        String::from_utf8(out.stderr).unwrap(),
        ".: 1 check diagnostics\n"
    );
}

#[test]
fn tangstd_rust_is_clean() {
    let std = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../tangstd/rust");
    if !std.join("Cargo.toml").is_file() {
        eprintln!("skipped: {} not found", std.display());
        return;
    }
    let (code, out, err) = tangdown(&["check", "custom", std.to_str().unwrap()]);
    assert_eq!(
        (code, out.as_str(), err.as_str()),
        (0, "check 0, lint 0\n", "")
    );
}
