use super::*;
use yaml_rust2::{Yaml, YamlLoader};

/// Split the top level of an argument list without touching nested values or strings.
fn parts(s: &str) -> Res<Vec<&str>> {
    if s.trim().is_empty() {
        return Ok(vec![]);
    }
    let (mut quote, mut escape, mut start) = (false, false, 0);
    let mut stack = vec![];
    let mut result = vec![];
    for (i, c) in s.char_indices() {
        if escape {
            escape = false;
            continue;
        }
        if quote && c == '\\' {
            escape = true;
            continue;
        }
        if c == '"' {
            quote = !quote;
            continue;
        }
        if quote {
            continue;
        }
        match c {
            '[' => stack.push(']'),
            '{' => stack.push('}'),
            ']' | '}' if stack.pop() != Some(c) => return Err("unbalanced argument block".into()),
            ',' if stack.is_empty() => {
                result.push(s[start..i].trim());
                start = i + 1
            }
            _ => {}
        }
    }
    if quote || !stack.is_empty() {
        return Err("unfinished value".into());
    }
    result.push(s[start..].trim());
    Ok(result)
}
pub(super) fn block(s: &str, empty: bool) -> Res<Vec<(&str, &str)>> {
    let body = s
        .strip_prefix('{')
        .and_then(|s| s.strip_suffix('}'))
        .ok_or("expected argument block")?;
    let mut seen = BTreeSet::new();
    static VALID: std::sync::LazyLock<Regex> =
        std::sync::LazyLock::new(|| Regex::new(r"^[\pL_][\pL\pN_-]*$").unwrap());
    let mut entries = vec![];
    for text in parts(body)? {
        let (name, value) = text.split_once(':').ok_or("expected name: value")?;
        let name = name.trim();
        if !VALID.is_match(name) || !seen.insert(name) {
            return Err(format!("invalid or duplicate argument {name:?}"));
        }
        entries.push((name, value.trim()))
    }
    if entries.is_empty() && !empty {
        return Err("empty argument block".into());
    }
    Ok(entries)
}
fn string(s: &str) -> Res<String> {
    if !s.starts_with('"')
        || !s.ends_with('"')
        || !Regex::new(r#"^"(?:[^"\\\x00-\x1f]|\\(?:["\\/bfnrt]|u[0-9a-fA-F]{4}))*"$"#)
            .unwrap()
            .is_match(s)
    {
        return Err(format!("invalid string {s}"));
    }
    match YamlLoader::load_from_str(s)
        .map_err(|e| e.to_string())?
        .as_slice()
    {
        [Yaml::String(v)] => Ok(v.clone()),
        _ => Err("invalid string".into()),
    }
}
pub(super) fn list(s: &str) -> Res<Vec<String>> {
    let v = s
        .strip_prefix('[')
        .and_then(|s| s.strip_suffix(']'))
        .ok_or("expected string list")?;
    parts(v)?.into_iter().map(string).collect()
}
fn path(s: &str, k: bool, output: bool) -> Res<String> {
    let mut steps = Vec::new();
    if let Some(p) = pair(
        r#"(?:judgments|ctx\["judgments"\])%L(?:%L)?"#,
        r#"(?:판정|맥락\["judgments"\])%L(?:%L)?"#,
        s,
        k,
    ) {
        if !matches!(p[2].as_str(), "" | "verdict" | "results") {
            return Err(format!("unknown judgment field {}", p[2]));
        }
        steps.push("judgments".to_owned());
        steps.push(p[1].clone());
        if !p[2].is_empty() {
            steps.push(p[2].clone())
        }
    } else {
        let p = pair("ctx%L(?:%L)?", "맥락%L(?:%L)?", s, k)
            .ok_or_else(|| format!("invalid context reference {s}"))?;
        steps.extend(p.into_iter().skip(1).filter(|x| !x.is_empty()));
    }
    if output && steps[0] == "judgments" {
        return Err("judgments is read-only".into());
    }
    Ok(format!(
        "vec![{}]",
        steps
            .iter()
            .map(|a| format!("{a:?}.into()"))
            .collect::<Vec<_>>()
            .join(",")
    ))
}
fn value(s: &str, k: bool, depth: usize) -> Res<String> {
    let v = if s.starts_with('"') {
        format!("{:?}.to_string()", string(s)?)
    } else if s.starts_with("ctx")
        || s.starts_with("맥락")
        || s.starts_with("judgments")
        || s.starts_with("판정")
    {
        format!("tangine::CtxRef{{path:{}}}", path(s, k, false)?)
    } else if s.starts_with('{') && depth < 3 {
        let pairs = block(s, true)?
            .into_iter()
            .map(|(n, v)| Ok(format!("({n:?}.to_string(),{})", value(v, k, 3)?)))
            .collect::<Res<Vec<_>>>()?;
        format!(
            "std::collections::HashMap::<String, Rc<dyn Any>>::from([{}])",
            pairs.join(",")
        )
    } else if s.starts_with('[') && s.ends_with(']') && depth == 1 {
        let vals = parts(&s[1..s.len() - 1])?
            .into_iter()
            .map(|v| value(v, k, 2))
            .collect::<Res<Vec<_>>>()?;
        format!("Vec::<Rc<dyn Any>>::from([{}])", vals.join(","))
    } else if s == "null" {
        "()".into()
    } else if matches!(s, "true" | "false") {
        s.to_owned()
    } else if captures(r"-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?", s).is_some() {
        if let Ok(i) = s.parse::<i64>() {
            format!("{i}i64")
        } else if s.contains(['.', 'e', 'E']) && s.parse::<f64>().is_ok_and(f64::is_finite) {
            format!("{s}f64")
        } else {
            return Err(format!("out-of-range number {s}"));
        }
    } else {
        return Err(format!("invalid value {s}"));
    };
    Ok(format!("Rc::new({v}) as Rc<dyn Any>"))
}
pub(super) fn arguments(s: &str, k: bool, outs: bool) -> Res<Vec<String>> {
    let mut seen = BTreeSet::new();
    let mut result = vec![];
    for (n, v) in block(s, false)? {
        if outs {
            let p = path(v, k, true)?;
            if !seen.insert(p.clone()) {
                return Err(format!("duplicate output path {v}"));
            }
            result.push(format!("tangine::OutSpec{{name:{n:?}.into(),path:{p}}}"))
        } else {
            result.push(format!(
                "tangine::InSpec{{name:{n:?}.into(),value:{},..Default::default()}}",
                value(v, k, 1)?
            ))
        }
    }
    Ok(result)
}
