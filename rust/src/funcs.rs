//! The registration rules of one module folder: the signatures of its
//! top-level public functions, its `FUNCS` registry and the entries in it
//! (TSV-003, TSV-006 to TSV-010).

use std::collections::HashMap;
use std::sync::LazyLock;

use quote::ToTokens;
use regex::Regex;
use syn::{Expr, Item, Lit, Visibility};

use crate::codes;
use crate::diag::Diagnostic;
use crate::source::{is_test_only, item_attrs, RsFile};

/// The kind of a host function.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Kind {
    Rule,
    Do,
}

impl Kind {
    fn as_str(self) -> &'static str {
        match self {
            Kind::Rule => "rule",
            Kind::Do => "do",
        }
    }
}

/// Parameter types of a rule and a do, normalized (`norm_type`).
const PARAMS: &str = "&dynContext,&[Rc<dynSpec>]";

/// Results of a rule, a do and the deprecated value form, normalized.
const RULE_RESULT: &str = "Result<(f64,Option<Rc<dynAny>>),Box<dynError>>";
const RULE_BOOL_RESULT: &str = "Result<(bool,Option<Rc<dynAny>>),Box<dynError>>";
const DO_RESULT: &str = "Result<(),Box<dynError>>";
const VALUE_RESULTS: &[&str] = &[
    "Result<Option<Rc<dynAny>>,Box<dynError>>",
    "Result<Rc<dynAny>,Box<dynError>>",
];

/// Path prefixes that name the same std and tangine types (tangine's
/// `Registry::check` strips std::rc::, std::any::, std::error:: and
/// tangine::; core and alloc name the same items).
static TYPE_PREFIX: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"(?:::)?(?:(?:std|core|alloc)::(?:rc|any|error|boxed|option|result)|tangine)::")
        .expect("valid regex")
});

/// The type as compact text without spaces or std/tangine prefixes, as
/// tangine's `Registry::check` compares signatures.
pub fn norm_type(ty: &syn::Type) -> String {
    let s: String = ty
        .to_token_stream()
        .to_string()
        .split_whitespace()
        .collect();
    TYPE_PREFIX.replace_all(&s, "").to_string()
}

/// The kind of a top-level function from its signature, as tangine's
/// `Func::Rule` (`RuleFn`, or the older bool form) and `Func::Do`
/// (`DoFn`) take it. Otherwise None and why, to follow "func NAME".
pub fn host_shape(sig: &syn::Signature) -> (Option<Kind>, String) {
    if !sig.generics.params.is_empty() || sig.generics.where_clause.is_some() {
        return (
            None,
            "has generic parameters; a rule or do function is not generic".into(),
        );
    }
    if sig.constness.is_some()
        || sig.asyncness.is_some()
        || sig.unsafety.is_some()
        || sig.abi.is_some()
        || sig.variadic.is_some()
    {
        return (
            None,
            "is const, async, unsafe or extern; a rule or do function is a plain fn".into(),
        );
    }
    let params: Vec<String> = sig
        .inputs
        .iter()
        .map(|a| match a {
            syn::FnArg::Typed(t) => norm_type(&t.ty),
            syn::FnArg::Receiver(_) => "self".into(),
        })
        .collect();
    let result = match &sig.output {
        syn::ReturnType::Default => "()".to_string(),
        syn::ReturnType::Type(_, t) => norm_type(t),
    };
    let params = params.join(",");
    match (params == PARAMS, result.as_str()) {
        (true, RULE_RESULT | RULE_BOOL_RESULT) => (Some(Kind::Rule), String::new()),
        (true, DO_RESULT) => (Some(Kind::Do), String::new()),
        (true, r) if VALUE_RESULTS.contains(&r) => (
            None,
            "has the deprecated value signature -> Result<Option<Rc<dyn Any>>, Box<dyn Error>>; write a do function that gives its results through out: in its usage".into(),
        ),
        _ => (
            None,
            "is neither a rule fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(f64, Option<Rc<dyn Any>>), Box<dyn Error>> nor a do fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>>".into(),
        ),
    }
}

/// tangine's `snake_case` (pub(crate) there): the function name of a
/// registry key. IsCEOOverride → is_ceo_override, JSONStatus → json_status.
pub fn snake_case(s: &str) -> String {
    let cs: Vec<char> = s.chars().collect();
    let mut out = String::new();
    for (i, &c) in cs.iter().enumerate() {
        if c.is_uppercase() && i > 0 {
            let prev = cs[i - 1];
            let next_lower = cs.get(i + 1).is_some_and(|n| n.is_lowercase());
            if prev.is_lowercase() || prev.is_ascii_digit() || (prev.is_uppercase() && next_lower) {
                out.push('_');
            }
        }
        out.extend(c.to_lowercase());
    }
    out
}

/// A top-level function of the folder (its first declaration).
struct TopFn {
    public: bool,
    kind: Option<Kind>,
    reason: String,
    at: (usize, usize, usize),
}

/// The state of the rules over one module folder.
struct Builder<'a> {
    path: &'a str,
    files: &'a [RsFile],
    diags: Vec<Diagnostic>,
    names: HashMap<String, (usize, usize, usize)>,
    fns: HashMap<String, TopFn>,
    pub_fns: Vec<String>,
    funcs: Option<(usize, &'a syn::Ident, &'a Expr)>,
    registered: Vec<String>,
}

/// Checks the module folder `path` made of files: TSV-003, TSV-006,
/// TSV-007, TSV-008, TSV-009, TSV-010.
pub fn check_package(path: &str, files: &[RsFile], binary_root: bool) -> Vec<Diagnostic> {
    let mut b = Builder {
        path,
        files,
        diags: Vec::new(),
        names: HashMap::new(),
        fns: HashMap::new(),
        pub_fns: Vec::new(),
        funcs: None,
        registered: Vec::new(),
    };
    for (fi, f) in files.iter().enumerate() {
        for item in &f.ast.items {
            if !is_test_only(item_attrs(item)) {
                b.item(fi, item);
            }
        }
    }
    if binary_root {
        b.binary_root();
    }
    if b.read_funcs() {
        b.unregistered();
    }
    b.diags
}

impl<'a> Builder<'a> {
    fn diag(&mut self, at: (usize, usize, usize), code: &'static str, message: String) {
        let (fi, line, col) = at;
        self.diags.push(Diagnostic::new(
            &self.files[fi].path,
            line,
            col,
            code,
            message,
        ));
    }

    fn at(&self, fi: usize, s: impl syn::spanned::Spanned) -> (usize, usize, usize) {
        let (l, c) = self.files[fi].pos(s);
        (fi, l, c)
    }

    /// One top-level item of file fi: functions and FUNCS.
    fn item(&mut self, fi: usize, item: &'a Item) {
        match item {
            Item::Fn(f) => {
                let public = matches!(f.vis, Visibility::Public(_));
                let name = f.sig.ident.to_string();
                let at = self.at(fi, &f.sig.ident);
                if public {
                    self.declare(&name, at);
                }
                let replace = self.fns.get(&name).is_none_or(|t| !t.public && public);
                if replace {
                    let (kind, reason) = host_shape(&f.sig);
                    if public && !self.pub_fns.contains(&name) {
                        self.pub_fns.push(name.clone());
                    }
                    self.fns.insert(
                        name,
                        TopFn {
                            public,
                            kind,
                            reason,
                            at,
                        },
                    );
                }
            }
            Item::Static(s) if s.ident == "FUNCS" => self.funcs_item(fi, &s.ident, &s.expr),
            Item::Const(c) if c.ident == "FUNCS" => self.funcs_item(fi, &c.ident, &c.expr),
            _ => {}
        }
    }

    fn funcs_item(&mut self, fi: usize, id: &'a syn::Ident, e: &'a Expr) {
        let at = self.at(fi, id);
        self.declare("FUNCS", at);
        if self.funcs.is_none() {
            self.funcs = Some((fi, id, e));
        }
    }

    /// Records a public name of the folder; a name seen before is TSV-006
    /// at the later one (tangine matches FUNCS keys by name across the
    /// folder's files).
    fn declare(&mut self, name: &str, at: (usize, usize, usize)) {
        if let Some(&(ffi, fl, fc)) = self.names.get(name) {
            let first = self.files[ffi].path.clone();
            self.diag(
                at,
                codes::DUPLICATE,
                format!(
                    "{name} is declared again in {}; first declared at {first}:{fl}:{fc}",
                    self.path
                ),
            );
            return;
        }
        self.names.insert(name.to_string(), at);
    }

    /// TSV-003 at `fn main` (or the top) of src/main.rs of a binary crate.
    fn binary_root(&mut self) {
        let Some(fi) = self.files.iter().position(|f| f.path.ends_with("main.rs")) else {
            return;
        };
        let at = self.files[fi]
            .ast
            .items
            .iter()
            .find_map(|i| match i {
                Item::Fn(f) if f.sig.ident == "main" => Some(self.at(fi, &f.sig.ident)),
                _ => None,
            })
            .unwrap_or((fi, 1, 1));
        self.diag(
            at,
            codes::PACKAGE_MAIN,
            format!("{} is a binary crate (src/main.rs without src/lib.rs), which cannot be imported, so its host functions can never be called", self.path),
        );
    }

    /// Reads FUNCS entry by entry. Without FUNCS nothing is registered and
    /// every name is known. A FUNCS not written as
    /// `LazyLock::new(|| Registry(BTreeMap::from([...])))` is TSV-007 and its
    /// names are unknown, as are those of entries not keyed by a string
    /// literal. The result is whether every registered name is known.
    fn read_funcs(&mut self) -> bool {
        let Some((fi, id, e)) = self.funcs else {
            return true;
        };
        let Some(elems) = registry_elems(e) else {
            let at = self.at(fi, id);
            self.diag(
                at,
                codes::FUNCS_LITERAL,
                format!("FUNCS in {} is not initialized with LazyLock::new(|| Registry(BTreeMap::from([...]))), so its entries cannot be read", self.path),
            );
            return false;
        };
        let mut known = true;
        for el in elems {
            known = self.funcs_element(fi, el) && known;
        }
        known
    }

    /// One element of the FUNCS array: a ("Key", FuncEntry {..}) pair.
    fn funcs_element(&mut self, fi: usize, el: &Expr) -> bool {
        let key = match strip(el) {
            Expr::Tuple(t) if t.elems.len() == 2 => {
                str_lit(&t.elems[0]).map(|k| (k, &t.elems[0], &t.elems[1]))
            }
            _ => None,
        };
        let Some((name, key_expr, value)) = key else {
            let at = self.at(fi, el);
            self.diag(
                at,
                codes::FUNCS_LITERAL,
                format!("FUNCS entry in {} is not keyed by a string literal ((\"Name\", FuncEntry {{ func: Func::Rule(name), usage: \"...\" }}))", self.path),
            );
            return false;
        };
        let at = self.at(fi, key_expr);
        self.registered.push(name.clone());
        match read_entry(value) {
            Err(why) => self.diag(
                at,
                codes::FUNCS_LITERAL,
                format!("FUNCS entry {name} {why}"),
            ),
            Ok((func, usage)) => self.entry(&name, at, func, &usage),
        }
        true
    }

    /// A readable entry: its func must be Func::Rule(f) or Func::Do(f) for
    /// a public function f of the folder whose snake_case key it is, with
    /// that signature (TSV-008); its usage must parse (TSV-009).
    fn entry(&mut self, name: &str, at: (usize, usize, usize), func: Option<&Expr>, usage: &str) {
        let declared = func.and_then(func_variant);
        if let Some(why) = self.entry_problem(name, func, declared.as_ref()) {
            self.diag(at, codes::FUNCS_ENTRY, format!("FUNCS entry {name} {why}"));
        }
        let bad = match tangine::parse_usage(usage) {
            Err(e) => Some(e.to_string()),
            Ok(u)
                if declared.as_ref().is_some_and(|d| d.0 == Kind::Rule)
                    && u.out.as_ref().is_some_and(|o| !o.is_empty()) =>
            {
                Some("a rule has no out:".into())
            }
            Ok(_) => None,
        };
        if let Some(bad) = bad {
            self.diag(
                at,
                codes::FUNCS_USAGE,
                format!("FUNCS entry {name} has an invalid usage: {bad}"),
            );
        }
    }

    fn entry_problem(
        &self,
        name: &str,
        func: Option<&Expr>,
        declared: Option<&(Kind, String)>,
    ) -> Option<String> {
        if func.is_none() {
            return Some("has no func".into());
        }
        let Some((variant, f)) = declared else {
            return Some("has a func that is not Func::Rule(name) or Func::Do(name) with the name of a function of this module".into());
        };
        let shown = format!(
            "Func::{}({f})",
            if *variant == Kind::Rule { "Rule" } else { "Do" }
        );
        if !name.starts_with(|c: char| c.is_ascii_uppercase()) {
            return Some(format!("has the key {name}; a key is the PascalCase name whose snake_case is the function name"));
        }
        if snake_case(name) != *f {
            return Some(format!(
                "has {shown}; the function name must be the snake_case of the key, {}",
                snake_case(name)
            ));
        }
        let Some(top) = self.fns.get(f) else {
            return Some(format!(
                "has {shown}, which is not a function declared in this module folder"
            ));
        };
        if !top.public {
            return Some(format!("has {shown}, which is not pub"));
        }
        match top.kind {
            None => Some(format!("has {shown}, which {}", top.reason)),
            Some(k) if k != *variant => Some(format!(
                "has {shown}, but {f} has the {} signature",
                k.as_str()
            )),
            Some(_) => None,
        }
    }

    /// TSV-010 at every public rule or do function missing from FUNCS.
    fn unregistered(&mut self) {
        let names = self.pub_fns.clone();
        for n in names {
            let top = &self.fns[&n];
            let Some(kind) = top.kind else { continue };
            if self.registered.iter().any(|k| snake_case(k) == n) {
                continue;
            }
            let at = top.at;
            self.diag(
                at,
                codes::UNREGISTERED,
                format!("public {} function {n} is not in FUNCS of {}; TANGDOWN calls only the functions registered there", kind.as_str(), self.path),
            );
        }
    }
}

/// e without parentheses and invisible groups.
fn strip(e: &Expr) -> &Expr {
    match e {
        Expr::Paren(p) => strip(&p.expr),
        Expr::Group(g) => strip(&g.expr),
        _ => e,
    }
}

/// The string value of a string literal expression.
fn str_lit(e: &Expr) -> Option<String> {
    match strip(e) {
        Expr::Lit(l) => match &l.lit {
            Lit::Str(s) => Some(s.value()),
            _ => None,
        },
        _ => None,
    }
}

/// The idents of a path expression without generic arguments.
fn path_idents(e: &Expr) -> Option<Vec<String>> {
    match strip(e) {
        Expr::Path(p)
            if p.qself.is_none() && p.path.segments.iter().all(|s| s.arguments.is_none()) =>
        {
            Some(
                p.path
                    .segments
                    .iter()
                    .map(|s| s.ident.to_string())
                    .collect(),
            )
        }
        _ => None,
    }
}

/// Whether idents end with want, the rest being an allowed prefix (none,
/// or tangine/std/core/alloc paths).
fn ends_with(idents: &[String], want: &[&str]) -> bool {
    idents.len() >= want.len()
        && idents[idents.len() - want.len()..]
            .iter()
            .zip(want)
            .all(|(a, b)| a == b)
        && {
            let prefix = &idents[..idents.len() - want.len()];
            prefix.is_empty() || matches!(prefix[0].as_str(), "tangine" | "std" | "core" | "alloc")
        }
}

/// A call `callee(args)` whose callee path ends with want.
fn call_of<'e>(e: &'e Expr, want: &[&str]) -> Option<Vec<&'e Expr>> {
    match strip(e) {
        Expr::Call(c) if path_idents(&c.func).is_some_and(|p| ends_with(&p, want)) => {
            Some(c.args.iter().collect())
        }
        _ => None,
    }
}

/// The elements of a FUNCS initializer
/// `LazyLock::new(|| Registry(BTreeMap::from([..])))` (the closure body may
/// be a block holding just that expression); `Registry(BTreeMap::new())`
/// and `Registry::default()` have none. None when it is another form.
fn registry_elems(e: &Expr) -> Option<Vec<&Expr>> {
    let args = call_of(e, &["LazyLock", "new"])?;
    let [Expr::Closure(c)] = args.as_slice().iter().map(|a| strip(a)).collect::<Vec<_>>()[..]
    else {
        return None;
    };
    if !c.inputs.is_empty() {
        return None;
    }
    let body = match strip(&c.body) {
        Expr::Block(b) if b.block.stmts.len() == 1 => match &b.block.stmts[0] {
            syn::Stmt::Expr(e, None) => e,
            _ => return None,
        },
        e => e,
    };
    if call_of(body, &["Registry", "default"]).is_some_and(|a| a.is_empty()) {
        return Some(Vec::new());
    }
    let reg = call_of(body, &["Registry"])?;
    let [map] = reg.as_slice() else { return None };
    if call_of(map, &["BTreeMap", "new"]).is_some_and(|a| a.is_empty()) {
        return Some(Vec::new());
    }
    let from = call_of(map, &["BTreeMap", "from"])?;
    match from.as_slice() {
        [arr] => match strip(arr) {
            Expr::Array(a) => Some(a.elems.iter().collect()),
            _ => None,
        },
        _ => None,
    }
}

/// Reads a FuncEntry literal: its func expression (if any) and usage
/// string. Err gives why it cannot be read, to follow "FUNCS entry NAME".
fn read_entry(v: &Expr) -> Result<(Option<&Expr>, String), String> {
    let lit =
        match strip(v) {
            Expr::Struct(s)
                if s.qself.is_none()
                    && s.rest.is_none()
                    && ends_with(
                        &s.path
                            .segments
                            .iter()
                            .map(|s| s.ident.to_string())
                            .collect::<Vec<_>>(),
                        &["FuncEntry"],
                    ) =>
            {
                s
            }
            _ => return Err(
                "is not a FuncEntry literal FuncEntry { func: Func::Rule(name), usage: \"...\" }"
                    .into(),
            ),
        };
    let mut func = None;
    let mut usage = String::new();
    for f in &lit.fields {
        let key = match &f.member {
            syn::Member::Named(id) => id.to_string(),
            syn::Member::Unnamed(i) => i.index.to_string(),
        };
        match key.as_str() {
            "func" => func = Some(&f.expr),
            "usage" => match str_lit(&f.expr) {
                Some(s) => usage = s,
                None => return Err("has a usage that is not a string literal".into()),
            },
            other => {
                return Err(format!(
                    "has the unknown field {other}; a FuncEntry has func and usage"
                ))
            }
        }
    }
    Ok((func, usage))
}

/// The variant and function name of `Func::Rule(f)` or `Func::Do(f)`.
fn func_variant(e: &Expr) -> Option<(Kind, String)> {
    let (kind, args) = if let Some(a) = call_of(e, &["Func", "Rule"]) {
        (Kind::Rule, a)
    } else {
        (Kind::Do, call_of(e, &["Func", "Do"])?)
    };
    let [arg] = args.as_slice() else { return None };
    match path_idents(arg)?.as_slice() {
        [f] => Some((kind, f.clone())),
        _ => None,
    }
}

/// Extract the same literal registry as check custom, for generator call validation.
pub(crate) fn signatures(src: &str) -> Result<HashMap<String, (Kind, tangine::Usage)>, String> {
    let file = syn::parse_file(src).map_err(|e| e.to_string())?;
    let entries = file
        .items
        .iter()
        .find_map(|i| match i {
            Item::Static(item) if item.ident == "FUNCS" => registry_elems(&item.expr),
            _ => None,
        })
        .ok_or("missing or unsupported FUNCS")?;
    let mut result = HashMap::new();
    for entry in entries {
        let Expr::Tuple(tuple) = strip(entry) else {
            return Err("invalid FUNCS entry".into());
        };
        if tuple.elems.len() != 2 {
            return Err("invalid FUNCS entry length".into());
        }
        let name = str_lit(&tuple.elems[0]).ok_or("invalid function name")?;
        let (func, usage) = read_entry(&tuple.elems[1])?;
        let (kind, _) = func.and_then(func_variant).ok_or("invalid function kind")?;
        let usage = tangine::parse_usage(&usage).map_err(|e| e.to_string())?;
        if result.insert(name.clone(), (kind, usage)).is_some() {
            return Err(format!("duplicate FUNCS entry {name}"));
        }
    }
    Ok(result)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sig(s: &str) -> syn::Signature {
        syn::parse_str::<syn::ItemFn>(&format!("{s} {{}}"))
            .unwrap()
            .sig
    }

    #[test]
    fn snake_case_matches_tangine() {
        for (k, want) in [
            ("IsCEOOverride", "is_ceo_override"),
            ("JSONStatus", "json_status"),
            ("GenerateSlug", "generate_slug"),
            ("IsUnder2FA", "is_under2_fa"),
            ("HasValue", "has_value"),
        ] {
            assert_eq!(snake_case(k), want, "{k}");
        }
    }

    #[test]
    fn host_shapes() {
        let rule = "pub fn r(ctx: &dyn Context, specs: &[Rc<dyn Spec>]) -> Result<(f64, Option<Rc<dyn Any>>), Box<dyn Error>>";
        assert_eq!(host_shape(&sig(rule)).0, Some(Kind::Rule));
        let full = "pub fn r(_: &dyn tangine::Context, _: &[std::rc::Rc<dyn tangine::Spec>]) -> Result<(bool, Option<::std::rc::Rc<dyn std::any::Any>>), Box<dyn std::error::Error>>";
        assert_eq!(host_shape(&sig(full)).0, Some(Kind::Rule));
        let d = "pub fn d(ctx: &dyn Context, specs: &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>>";
        assert_eq!(host_shape(&sig(d)).0, Some(Kind::Do));
        let value = "pub fn v(ctx: &dyn Context, specs: &[Rc<dyn Spec>]) -> Result<Option<Rc<dyn Any>>, Box<dyn Error>>";
        assert!(host_shape(&sig(value)).1.contains("deprecated value"));
        let generic =
            "pub fn g<C: Context>(ctx: &C, specs: &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>>";
        assert!(host_shape(&sig(generic)).1.contains("generic"));
        let other = "pub fn o(x: i32) -> i32";
        assert!(host_shape(&sig(other)).1.contains("neither"));
        let foreign = "pub fn f(ctx: &dyn other::Context, specs: &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>>";
        assert_eq!(host_shape(&sig(foreign)).0, None);
    }
}
