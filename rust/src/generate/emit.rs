use super::*;

fn host(doc: &Document, name: &str, kind: &str, inputs: &str, outputs: &str) -> Res<String> {
    if let Some((alias, key)) = name.split_once('.') {
        let path = doc
            .aliases
            .get(alias)
            .ok_or_else(|| format!("unknown alias {alias}"))?;
        if let Some(module) = path.strip_prefix("tangostd/") {
            if captures("[a-z][a-z0-9_]*", module).is_none() {
                return Err("invalid tangostd module".into());
            }
            validate_call(module, key, kind, inputs, outputs)?;
            return Ok(format!("{kind}(&tangostd::{module}::FUNCS, {key:?})?"));
        }
    }
    Ok(format!("{kind}(hosts, {name:?})?"))
}
/// Reuse check custom's literal reader when the standard library source is present.
fn validate_call(module: &str, key: &str, kind: &str, inputs: &str, outputs: &str) -> Res<()> {
    use crate::funcs::{self, Kind};
    type Catalog = std::collections::HashMap<String, (Kind, toulmin::Usage)>;
    thread_local! {static MODULES: std::cell::RefCell<BTreeMap<String,Catalog>>=Default::default();}
    let root = std::path::Path::new(env!("CARGO_MANIFEST_DIR")).join("../../tangostd/rust/src");
    if !root.is_dir() {
        return Ok(());
    }
    MODULES.with(|modules| {
        let mut modules = modules.borrow_mut();
        if !modules.contains_key(module) {
            let src = fs::read_to_string(root.join(module).join("mod.rs"))
                .map_err(|e| format!("tangostd/{module}: {e}"))?;
            modules.insert(module.into(), funcs::signatures(&src)?);
        }
        let (actual, usage) = modules[module]
            .get(key)
            .ok_or_else(|| format!("unknown function {module}.{key}"))?;
        if (*actual == Kind::Rule) != (kind == "predicate") {
            return Err(format!("wrong function kind for {module}.{key}"));
        }
        for (block, params, output) in [(inputs, &usage.r#in, false), (outputs, &usage.out, true)] {
            if let Some(start) = block.find('{') {
                let params = params.as_deref().unwrap_or_default();
                for (name, _) in values::block(&block[start..], false)? {
                    if !params
                        .iter()
                        .any(|p| p.name == name || !output && p.name == toulmin::WILDCARD_NAME)
                    {
                        return Err(format!(
                            "unknown {} {name} for {module}.{key}",
                            if output { "output" } else { "input" }
                        ));
                    }
                }
            }
        }
        Ok(())
    })
}
fn backing(doc: &Document, input: &str) -> Res<Vec<String>> {
    let mut result = vec![];
    if input.is_empty() {
        return Ok(result);
    }
    let mut text = input;
    while !text.starts_with('{') {
        let c = captures(
            if doc.ko {
                "%N(?: 그리고 (.+))?"
            } else {
                "%N(?: and (.+))?"
            },
            text,
        )
        .ok_or("expected definition or input block")?;
        result.push(
            doc.definitions
                .get(&c[1])
                .ok_or_else(|| format!("unknown definition {}", c[1]))?
                .clone(),
        );
        if c[2].is_empty() {
            return Ok(result);
        }
        text = &text[text.len() - c[2].len()..];
    }
    result.extend(values::arguments(text, doc.ko, false)?);
    Ok(result)
}
fn weight(w: &str) -> Res<String> {
    if !w.is_empty() && captures(r"(?:0(?:\.[0-9]{1,4})?|1(?:\.0{1,4})?)", w).is_none() {
        return Err(format!("invalid weight {w}"));
    }
    Ok(if w.is_empty() {
        "1.0".into()
    } else {
        format!("{w}f64")
    })
}
fn required(s: &str, k: bool) -> Option<String> {
    pair("%N is required", "%N (?:은|는) 필수다", s, k).map(|c| c[1].clone())
}
struct Node {
    name: String,
    role: String,
    checking: String,
    using: Option<Call>,
    quantifier: String,
    qualifier: String,
}
fn node(s: &str, k: bool) -> Res<Node> {
    let c = pair(
        r"%N is (?:a|an) (general|except|counter) rule(?: (.*?))?",
        r"%N (?:은|는) (?:(.+?) )?(일반|예외|반박) 규칙이다",
        s,
        k,
    )
    .ok_or("invalid case node")?;
    let (role, tail) = if k { (&c[3], &c[2]) } else { (&c[2], &c[3]) };
    let mut n = Node {
        name: c[1].clone(),
        role: match role.as_str() {
            "일반" | "general" => "rule",
            "반박" | "counter" => "counter",
            _ => "except",
        }
        .into(),
        checking: String::new(),
        using: None,
        quantifier: String::new(),
        qualifier: String::new(),
    };
    let mut tail = tail.clone();
    if let Some(q) = pair(
        r"(?:(.+) )?qualified (\S+)",
        r"(?:(.+) )?가중치 (\S+) 의",
        &tail,
        k,
    ) {
        n.qualifier = format!(".qualifier({})?", weight(&q[2])?);
        tail = q[1].clone();
    }
    if tail.is_empty() {
        return Ok(n);
    }
    if let Some(c) = pair(
        "checking %F(?: for (all|any) %N in ctx%L)?",
        "%F 판정 쓰는",
        &tail,
        k,
    ) {
        n.checking = reference(&c[1]);
        if !k && !c[2].is_empty() {
            if c[3] == "judgments" {
                return Err("judgments is read-only".into());
            }
            n.quantifier = format!(".{}({:?},{:?})?", c[2], c[4], c[3]);
        }
    } else if k && parse_quantifier(&tail, &mut n) {
        return Ok(n);
    } else if let Some(c) = pair(
        "using %F(?: with (.+))?",
        "(?:(.+) (?:을|를) 기준으로 하는 )?%F 쓰는",
        &tail,
        k,
    ) {
        n.using = Some(Call {
            name: reference(&c[if k { 2 } else { 1 }]),
            inputs: c[if k { 1 } else { 2 }].clone(),
        })
    } else {
        return Err(format!("invalid node modifier {tail}"));
    }
    Ok(n)
}
fn parse_quantifier(s: &str, n: &mut Node) -> bool {
    for (mode, grammar) in [
        ("all", "맥락%L 의 모든 %N (?:이|가) %F 판정 쓰는"),
        ("any", "맥락%L 의 %N 중 하나라도 %F 판정 쓰는"),
    ] {
        if let Some(c) = captures(grammar, s) {
            if c[2] == "judgments" {
                return false;
            }
            n.checking = reference(&c[3]);
            n.quantifier = format!(".{mode}({:?},{:?})?", c[1], c[2]);
            return true;
        }
    }
    false
}

type Edges = Vec<(String, String, String)>;
fn edge(s: &str, k: bool, edges: &mut Edges) -> Res<bool> {
    if let Some(c) = pair(
        "(?:don't|do not) %N when %N",
        "%N (?:이)?면 %N 무효다",
        s,
        k,
    ) {
        let (a, b) = if k { (1, 2) } else { (2, 1) };
        edges.push((c[a].clone(), c[b].clone(), "1.0".into()))
    } else if let Some(c) = pair(
        r"%N attacks %N with force (\S+)",
        r"%N (?:이)?면 %N (?:을|를) (\S+)의 세기로 공격한다",
        s,
        k,
    ) {
        edges.push((c[1].clone(), c[2].clone(), weight(&c[3])?))
    } else if let Some(c) = pair("%N supersedes %N", "%N (?:이)?면 %N 배제한다", s, k) {
        edges.push((c[1].clone(), c[2].clone(), String::new()))
    } else if let Some(c) = pair("supersede in order: (.+)", "(.+) 순서로 배제한다", s, k) {
        let names = c[1]
            .split(" > ")
            .map(|name| {
                captures("%N", name)
                    .map(|x| x[1].clone())
                    .ok_or("invalid supersede chain")
            })
            .collect::<Result<Vec<_>, _>>()?;
        if names.len() < 3 {
            return Err("expected three or more nodes".into());
        }
        for (i, a) in names.iter().enumerate() {
            for b in &names[i + 1..] {
                edges.push((a.clone(), b.clone(), String::new()))
            }
        }
    } else {
        return Ok(false);
    }
    Ok(true)
}
fn acyclic(edges: &[(String, String)]) -> Res<()> {
    let mut rest = edges.to_vec();
    while !rest.is_empty() {
        let sources: BTreeSet<_> = rest.iter().map(|(a, _)| a.clone()).collect();
        let before = rest.len();
        rest.retain(|(_, b)| sources.contains(b));
        if rest.len() == before {
            return Err(format!("cycle involving {}", rest[0].0));
        }
    }
    Ok(())
}
type Predicates = BTreeMap<String, (String, Vec<String>)>;
fn predicate(doc: &Document, call: &Call) -> Res<(String, Vec<String>)> {
    Ok((
        host(doc, &call.name, "predicate", &call.inputs, "")?,
        backing(doc, &call.inputs)?,
    ))
}
fn case(
    predicates: &Predicates,
    doc: &Document,
    name: &str,
    lines: &[Line],
    refs: &mut Vec<(String, String)>,
) -> Res<String> {
    let mut code = format!("{name:?} => {{\nlet graph=toulmin::Graph::new({name:?});\n");
    let opt = doc.options.get(name).copied().unwrap_or_default();
    let mut roles = BTreeMap::new();
    let mut ids = BTreeMap::new();
    let mut edges = vec![];
    for line in lines {
        let s = &line.text;
        if let Some(r) = required(s, doc.ko) {
            code += &format!("// requires ctx field {r:?}\n");
            continue;
        }
        if edge(s, doc.ko, &mut edges)? {
            continue;
        }
        let n = node(s, doc.ko).map_err(|e| format!("{}: {e}: {s}", line.number))?;
        let i = ids.len();
        insert(&mut ids, &n.name, i)?;
        roles.insert(n.name.clone(), n.role.clone());
        let mut specs = String::new();
        let closure = if !n.checking.is_empty() {
            if predicates.contains_key(&n.name) {
                return Err(format!(
                    "{}: checking node {:?} conflicts with a rule",
                    line.number, n.name
                ));
            }
            if !doc.known_cases.contains(&n.checking) {
                return Err(format!("unknown case {}", n.checking));
            }
            refs.push((name.into(), n.checking.clone()));
            code += "let bound=hosts.clone();\n";
            format!("move |c:&dyn Context,_:&[Rc<dyn Spec>]|{{let (v,ev)=evaluate({:?},c,&bound)?; Ok((v,ev))}}",n.checking)
        } else {
            let (function, inputs) = match (n.using, predicates.get(&n.name)) {
                (Some(_), Some(_)) => {
                    return Err(format!("{}: node has two predicates", line.number))
                }
                (Some(call), None) => predicate(doc, &call)?,
                (None, Some(p)) => p.clone(),
                (None, None) => (host(doc, &n.name, "predicate", "", "")?, vec![]),
            };
            code += &format!("let f={function};\n");
            for sp in inputs {
                specs += &format!("\n    .with_spec({sp})?")
            }
            "move |c:&dyn Context,b:&[Rc<dyn Spec>]| f(c,b)".into()
        };
        code += &format!(
            "let _node{i}=graph.{}({closure})?{specs}{}{};\n",
            n.role, n.quantifier, n.qualifier
        );
    }
    if ids.is_empty() {
        return Err(format!("empty case {name}"));
    }
    for supersede in [false, true] {
        if !supersede && opt.method == toulmin::EvalMethod::Recursive {
            check_recursive(&roles, &edges)?;
            continue;
        }
        acyclic(
            &edges
                .iter()
                .filter(|(_, _, f)| f.is_empty() == supersede)
                .map(|(a, b, _)| (a.clone(), b.clone()))
                .collect::<Vec<_>>(),
        )?
    }
    for (a, b, f) in edges {
        let i = ids.get(&a).ok_or_else(|| format!("unknown node {a}"))?;
        let j = ids.get(&b).ok_or_else(|| format!("unknown node {b}"))?;
        code += &if f.is_empty() {
            format!("_node{i}.supersedes(&_node{j})?;\n")
        } else {
            format!("_node{i}.attacks_with_force(&_node{j},{f})?;\n")
        };
    }
    let number = |i: usize, value: f64| {
        if let Some(path) = doc
            .option_paths
            .get(name)
            .map(|paths| &paths[i])
            .filter(|p| !p.is_empty())
        {
            return format!("case_number(ctx,{:?},{:?})?", path[0], path.get(1));
        }
        format!("{value:?}")
    };
    code+=&format!("let opt=toulmin::EvalOption{{method:toulmin::EvalMethod::{:?},alpha:{},n:{},..Default::default()}};\n",opt.method,number(0,opt.alpha),number(1,opt.n));
    code += "Ok(graph.evaluate_ref(ctx,Some(&opt))?)\n}\n";
    Ok(code)
}

struct Action {
    name: String,
    inputs: String,
    outputs: String,
    once: bool,
    condition: String,
    unless: bool,
    op: String,
    percent: String,
}
fn action(s: &str, k: bool) -> Res<Action> {
    if k {
        let c=captures(concat!(
           r"(?:%F ((?:이)?면|(?:이|가) 아니면|확신 ([0-9]+)% (이상이면|이하면|미만이면|초과면)) )?",
           r"(한 ?번만 )?(?:(\{.+\}) (?:로|으로) )?%F (?:한다|해서 (\{.+\}) 에 쓴다)"
        ),s).ok_or("invalid action")?;
        Ok(Action {
            name: reference(&c[7]),
            inputs: c[6].clone(),
            outputs: c[8].clone(),
            once: !c[5].is_empty(),
            condition: reference(&c[1]),
            unless: c[2].ends_with("아니면"),
            op: c[4].clone(),
            percent: c[3].clone(),
        })
    } else {
        let c=captures(concat!(
            r"do %F( once)?(?: with (\{.+?\}))?(?: into (\{.+?\}))?",
            r"(?: (when|unless) %F(?: if (at least|above|at most|less than) ([0-9]+)% certain)?)?"
        ),s).ok_or("invalid action")?;
        Ok(Action {
            name: reference(&c[1]),
            inputs: c[3].clone(),
            outputs: c[4].clone(),
            once: !c[2].is_empty(),
            condition: reference(&c[6]),
            unless: c[5] == "unless",
            op: c[7].clone(),
            percent: c[8].clone(),
        })
    }
}
fn step(
    doc: &Document,
    owner: &str,
    line: &Line,
    cache: &mut BTreeMap<String, usize>,
    index: usize,
) -> Res<String> {
    let mut code = String::new();
    let a = action(&line.text, doc.ko)?;
    let mut guards = vec![];
    if !a.condition.is_empty() {
        let target = &a.condition;
        if !doc.known_cases.contains(target) {
            return Err(format!("unknown condition {target}"));
        }
        let next = cache.len();
        let i = cache.entry(target.clone()).or_insert_with(|| {
            code += &format!("let verdict{next}=evaluate({target:?},ctx,hosts)?.0;\n");
            next
        });
        guards.push(format!(
            "verdict{i} {} 0.0",
            if a.unless { "<=" } else { ">" }
        ));
        if !a.op.is_empty() {
            if a.unless {
                return Err("unless does not take certainty".into());
            }
            let op = match a.op.as_str() {
                "at least" | "이상이면" => ">=",
                "above" | "초과면" => ">",
                "less than" | "미만이면" => "<",
                _ => "<=",
            };
            let percent = a
                .percent
                .parse::<u8>()
                .ok()
                .filter(|n| *n <= 100)
                .ok_or("invalid certainty")?;
            guards.push(format!(
                "verdict{i} {op} {:?}",
                f64::from(percent) / 50.0 - 1.0
            ));
        }
    }
    if a.once {
        let key = format!("once:{}.{owner}#{index}", doc.subject);
        // Go's onceScope walks from the current item towards the root.
        let suffix = (1..line.depth)
            .rev()
            .map(|d| format!("[{{_i{d}}}]"))
            .collect::<String>();
        if suffix.is_empty() {
            code += &format!("let once_key={key:?};\n");
        } else {
            code += &format!("let once_key=&format!(\"{{}}{suffix}\",{key:?});\n");
        }
        guards.push(
            "!root.get(once_key).is_some_and(|v|v.downcast_ref::<bool>()==Some(&true))".into(),
        );
    }
    if !guards.is_empty() {
        code += &format!("if {} {{\n", guards.join(" && "))
    }
    let mut specs = vec![];
    for (s, out) in [(&a.inputs, false), (&a.outputs, true)] {
        if !s.is_empty() {
            for sp in values::arguments(s, doc.ko, out)? {
                specs.push(format!("Rc::new({sp}) as Rc<dyn Spec>"))
            }
        }
    }
    let call = host(doc, &a.name, "action", &a.inputs, &a.outputs)?;
    code += &format!("{call}(ctx,&[{}])?;\n", specs.join(","));
    if a.once {
        code += "root.set(once_key,Rc::new(true));\n"
    }
    if !guards.is_empty() {
        code += "}\n"
    }
    Ok(code)
}

pub(super) fn body(
    doc: &Document,
    owner: &str,
    lines: &[Line],
    depth: usize,
    index: &mut usize,
) -> Res<String> {
    if lines.is_empty() {
        return Err(format!("empty body in {owner}"));
    }
    let mut cache = BTreeMap::new();
    let mut code = String::new();
    let mut i = 0;
    while i < lines.len() {
        let l = &lines[i];
        i += 1;
        if l.depth != depth {
            return Err(format!("{}: unexpected nested statement", l.number));
        }
        if let Some(c) = pair(
            "for each %N in ctx%L",
            "맥락%L 의 (?:각|모든) %N 에 대하여",
            &l.text,
            doc.ko,
        ) {
            let (item, list) = if doc.ko {
                (&c[2], &c[1])
            } else {
                (&c[1], &c[2])
            };
            if item == "judgments" {
                return Err("judgments is read-only".into());
            }
            let start = i;
            while i < lines.len() && lines[i].depth > depth {
                i += 1
            }
            code += &format!("each(ctx,{list:?},{item:?},|ctx,_i{depth}|{{\n");
            code += &body(doc, owner, &lines[start..i], depth + 1, index)?;
            code += "})?;\n";
        } else if let Some(r) = required(&l.text, doc.ko) {
            code += &format!("required(ctx, {r:?})?;\n")
        } else {
            code += &step(doc, owner, l, &mut cache, *index)
                .map_err(|e| format!("{}: {e}: {}", l.number, l.text))?;
            *index += 1;
        }
    }
    code += "Ok(())\n";
    Ok(code)
}

pub(super) fn generate(docs: &[Document]) -> Res<String> {
    let mut code = String::new();
    let mut refs = vec![];
    let mut predicates = Predicates::new();
    for doc in docs {
        for (name, call) in &doc.rules {
            insert(&mut predicates, name, predicate(doc, call)?)?;
        }
    }
    code += r#"
#[allow(unused_variables)]
pub fn evaluate(name:&str,ctx:&dyn Context,hosts:&Registry)->Result<(f64,Option<Rc<dyn Any>>),Failure>{
match name{
"#;
    for doc in docs {
        for (n, lines) in &doc.cases {
            code += &case(&predicates, doc, n, lines, &mut refs)?
        }
    }
    acyclic(&refs)?;
    code += r#"_=>Err(format!("unknown case {name}").into()),
}
}

#[allow(unused_variables)]
pub fn execute(name:&str,ctx:&dyn Context,hosts:&Registry)->Result<(),Failure>{
let root=ctx;
match name{
"#;
    for doc in docs {
        for (n, lines) in &doc.endpoints {
            code += &format!("{n:?}=>{{\n");
            code += &body(doc, n, lines, 1, &mut 0)?;
            code += "}\n"
        }
    }
    code += r#"_=>Err(format!("unknown endpoint {name}").into()),
}
}
"#;
    code = indent(&code);
    if docs
        .iter()
        .any(|doc| doc.endpoints.values().flatten().any(|l| l.depth > 1))
    {
        code = format!("{}{}", include_str!("each.rs.in"), code)
    }

    code += &indent(&internal::emit(docs)?);
    Ok(format!("{}{}", include_str!("runtime.rs.in"), code))
}

/// Body templates put opening and closing braces on line boundaries.
/// Quoted source values stay inside their statement.
fn indent(body: &str) -> String {
    let mut code = String::new();
    let mut depth: usize = 0;
    for line in body.lines() {
        if line.starts_with('}') || line == "];" {
            depth = depth.saturating_sub(1)
        }
        if !line.is_empty() {
            code += &"    ".repeat(depth)
        }
        code += line;
        code.push('\n');
        if line.ends_with('{') || line.ends_with("=&[") {
            depth += 1
        }
    }
    code
}

fn check_recursive(
    roles: &BTreeMap<String, String>,
    edges: &[(String, String, String)],
) -> Res<()> {
    let mut reverse: BTreeMap<_, Vec<&String>> = roles.keys().map(|k| (k, vec![])).collect();
    let mut terminals: BTreeSet<_> = roles.keys().collect();
    for (from, to, force) in edges {
        if force.is_empty() {
            continue;
        }
        if !roles.contains_key(from) {
            return Err(format!("unknown node {from}"));
        }
        reverse
            .get_mut(to)
            .ok_or_else(|| format!("unknown node {to}"))?
            .push(from);
        terminals.remove(from);
    }
    if terminals.len() != 1 {
        return Err("expected one terminal claim".into());
    }
    let claim = terminals.pop_first().unwrap();
    if roles[claim] != "rule" {
        return Err("claim must be a general rule".into());
    }
    let ancestors = |key: &String| {
        let mut todo = reverse[key].clone();
        let mut seen = BTreeSet::new();
        while let Some(node) = todo.pop() {
            if seen.insert(node) {
                todo.extend(&reverse[node]);
            }
        }
        seen
    };
    if ancestors(claim).len() + 1 != roles.len() {
        return Err("closed attack cycle".into());
    }
    for (key, role) in roles {
        if role == "except" && ancestors(key).contains(key) {
            return Err(format!("exception in attack cycle at {key}"));
        }
    }
    Ok(())
}
