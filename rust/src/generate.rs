//! Native TANGEUL reader and Rust source generator.
use regex::Regex;
use std::{
    collections::{BTreeMap, BTreeSet},
    fs,
    io::Write,
    path::PathBuf,
};

mod emit;
mod internal;
mod syntax;
mod values;
type Res<T> = Result<T, String>;

pub(super) struct Options {
    source: PathBuf,
    out: Option<PathBuf>,
}
pub(super) fn options(args: &[String]) -> Res<Options> {
    let (mut path, mut out) = (None, None);
    let mut args = args.iter();
    while let Some(arg) = args.next() {
        match arg.as_str() {
            "-t" | "--target" => {
                if args.next().map(String::as_str) != Some("rust") {
                    return Err("expected -t rust".into());
                }
            }
            "-o" | "--out" => out = Some(PathBuf::from(args.next().ok_or("missing output path")?)),
            s if s.starts_with('-') => return Err(format!("unknown flag: {s}")),
            s if path.is_none() => path = Some(PathBuf::from(s)),
            _ => return Err("expected one input path".into()),
        }
    }
    Ok(Options {
        source: path.ok_or("missing input path")?,
        out,
    })
}
pub(super) fn run(opt: Options, out: &mut dyn Write) -> Res<()> {
    let mut paths = vec![];
    if opt.source.is_dir() {
        for item in fs::read_dir(&opt.source).map_err(|e| e.to_string())? {
            let path = item.map_err(|e| e.to_string())?.path();
            if path.is_file() && path.to_string_lossy().ends_with(".tango.md") {
                paths.push(path)
            }
        }
        paths.sort();
    } else {
        paths.push(opt.source.clone())
    }
    let mut docs = vec![];
    for path in paths {
        let src = fs::read_to_string(&path).map_err(|e| format!("{}: {e}", path.display()))?;
        docs.push(syntax::parse(&src).map_err(|e| format!("{}:{e}", path.display()))?);
    }
    let code = compile(docs).map_err(|e| format!("{}: {e}", opt.source.display()))?;
    if let Some(mut path) = opt.out {
        if path.is_dir() {
            path.push(if opt.source.is_dir() {
                "tango".as_ref()
            } else {
                opt.source.file_stem().ok_or("missing file name")?
            });
            path.set_extension("rs");
        }
        if path.canonicalize().ok() == opt.source.canonicalize().ok() {
            return Err("cannot overwrite source".into());
        }
        fs::write(path, code).map_err(|e| e.to_string())
    } else {
        out.write_all(code.as_bytes()).map_err(|e| e.to_string())
    }
}
fn compile(mut docs: Vec<Document>) -> Res<String> {
    let package = &docs.first().ok_or("no .tango.md documents")?.package;
    let mut definitions = BTreeMap::new();
    let mut names = BTreeSet::new();
    let mut cases = BTreeSet::new();
    let mut endpoints = BTreeSet::new();
    for doc in &docs {
        if &doc.package != package {
            return Err("documents declare different packages".into());
        }
        if !names.insert(&doc.subject) {
            return Err(format!("duplicate subject {}", doc.subject));
        }
        for (name, def) in &doc.definitions {
            insert(&mut definitions, name, def.clone())?;
        }
        for name in doc.cases.keys() {
            if !cases.insert(name.clone()) {
                return Err(format!("duplicate case {name}"));
            }
        }
        for name in doc.endpoints.keys() {
            if !endpoints.insert(name) {
                return Err(format!("duplicate endpoint {name}"));
            }
        }
    }
    for doc in &mut docs {
        for (name, system) in &doc.systems {
            let mut seen = BTreeSet::new();
            for case in system.claims.iter().chain(&system.stops) {
                if !cases.contains(case) || !seen.insert(case) {
                    return Err(format!("unknown or repeated case {case} in system {name}"));
                }
            }
        }
        doc.known_cases = cases.clone();
        doc.definitions = definitions.clone();
    }
    let code = emit::generate(&docs)?;
    syn::parse_file(&code).map_err(|e| format!("generated Rust syntax: {e}"))?;
    Ok(code)
}

#[derive(Default)]
struct Document {
    subject: String,
    package: String,
    known_cases: BTreeSet<String>,
    ko: bool,
    aliases: BTreeMap<String, String>,
    definitions: BTreeMap<String, String>,
    rules: BTreeMap<String, Call>,
    systems: BTreeMap<String, System>,
    cases: BTreeMap<String, Vec<Line>>,
    options: BTreeMap<String, toulmin::EvalOption>,
    option_paths: BTreeMap<String, [Vec<String>; 2]>,
    endpoints: BTreeMap<String, Vec<Line>>,
    internal: Vec<internal::Trigger>,
}
#[derive(Default)]
struct System {
    limit: usize,
    claims: Vec<String>,
    stops: Vec<String>,
}
struct Line {
    rates: Vec<String>,
    number: usize,
    depth: usize,
    text: String,
}
#[derive(Clone)]
struct Call {
    name: String,
    inputs: String,
}
fn captures(pattern: &str, s: &str) -> Option<Vec<String>> {
    thread_local! {static GRAMMAR:std::cell::RefCell<BTreeMap<String,Regex>>=Default::default();}
    GRAMMAR.with(|rules| {
        let mut rules = rules.borrow_mut();
        let re = rules.entry(pattern.into()).or_insert_with(|| {
            let re = pattern
                .replace("%F", r"(\x60[^\x60]+\x60(?:\.\x60[^\x60]+\x60)?)")
                .replace("%N", r"\x60([^\x60]+)\x60")
                .replace("%L", r#"\["([^"\\]+)"\]"#);
            Regex::new(&format!("^(?:{re})$")).expect("static TANGEUL grammar")
        });
        Some(
            re.captures(s)?
                .iter()
                .map(|v| v.map_or("", |m| m.as_str()).to_owned())
                .collect(),
        )
    })
}
fn pair(en: &str, ko: &str, s: &str, k: bool) -> Option<Vec<String>> {
    captures(if k { ko } else { en }, s)
}
fn insert<T>(map: &mut BTreeMap<String, T>, name: &str, value: T) -> Res<()> {
    if map.insert(name.to_owned(), value).is_some() {
        return Err(format!("duplicate name {name}"));
    }
    Ok(())
}
fn reference(s: &str) -> String {
    s.replace('\x60', "")
}

#[cfg(test)]
mod tests;
