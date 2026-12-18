use super::*;

pub(super) fn parse(src: &str) -> Res<Document> {
    let names = [
        "Subject",
        "See",
        "Definitions",
        "Rules",
        "Cases",
        "Provides",
        "Internal",
        "Systems",
        "주제",
        "참조",
        "정의",
        "규칙",
        "사안",
        "업무",
        "내부",
        "시스템",
    ];
    let mut doc = Document::default();
    let mut locale = None;
    let mut fence = None;
    let mut section = None;
    let mut sections = BTreeSet::new();
    let mut current = String::new();
    let mut retained = BTreeSet::new();
    let mut numbers = Vec::new();
    for (i, line) in src.lines().enumerate() {
        let number = i + 1;
        let line = line.trim_end();
        if line.is_empty() {
            continue;
        }
        if line.starts_with("\x60\x60\x60") || line.starts_with("~~~") {
            let mark = &line[..3];
            if fence == Some(mark) {
                fence = None
            } else if fence.is_none() {
                fence = Some(mark)
            }
            continue;
        }
        if fence.is_some() {
            continue;
        }
        if line.starts_with('#') {
            current.clear();
            section = None;
            if let Some(name) = line.strip_prefix("## tango:") {
                let index = names
                    .iter()
                    .position(|n| *n == name)
                    .ok_or_else(|| format!("{number}: unknown section {name}"))?;
                if !sections.insert(index) {
                    return Err(format!("{number}: duplicate section {name}"));
                }
                doc.ko = index >= 8;
                if locale.replace(doc.ko).is_some_and(|prev| prev != doc.ko) {
                    return Err(format!("{number}: mixed document locales"));
                }
                section = Some(index % 8);
            }
            continue;
        }
        let Some(sec) = section else { continue };
        let k = doc.ko;
        let at = |msg: &str| format!("{number}: {msg}: {line}");
        if let Some(s) = line.strip_prefix("- ") {
            numbers.clear();
            if s.starts_with("~~") && s.ends_with("~~") {
                continue;
            }
            let result = match sec {
                0 => {
                    let c = pair("this document is %N of %N", "이 문서는 %N 의 %N 이다", s, k)
                        .ok_or_else(|| at("invalid subject"))?;
                    if !doc.subject.is_empty() {
                        return Err(at("duplicate subject"));
                    }
                    doc.package = c[if k { 1 } else { 2 }].clone();
                    doc.subject = c[if k { 2 } else { 1 }].clone();
                    Ok(())
                }
                1 => {
                    let c = pair("see %N from %N", "%N (?:은|는) %N 에서 참조한다", s, k)
                        .ok_or_else(|| at("invalid reference"))?;
                    if c[2]
                        .split('/')
                        .next()
                        .is_some_and(|x| x.contains('.') && x != "." && x != "..")
                    {
                        return Err(at("expected logical path"));
                    }
                    insert(&mut doc.aliases, &c[1], c[2].clone())
                }
                2 => {
                    let c = pair(
                        r"%N means (\[.*\])",
                        r"%N (?:은|는) (\[.*\]) (?:을|를) 뜻한다",
                        s,
                        k,
                    )
                    .ok_or_else(|| at("expected a string-list definition"))?;
                    let strings = values::list(&c[2]).map_err(|e| at(&e))?;
                    let items = strings
                        .iter()
                        .map(|s| format!("{s:?}.to_string()"))
                        .collect::<Vec<_>>()
                        .join(",");
                    insert(
                        &mut doc.definitions,
                        &c[1],
                        format!("toulmin::StringListSpec::new({:?},&[{items}])", c[1]),
                    )
                }
                3 => {
                    let c = pair(
                        r"%N uses %F(?: with (.+?))?",
                        r"%N (?:은|는) (?:(.+?) (?:을|를) 기준으로 하는 )?%F 쓰는 규칙이다",
                        s,
                        k,
                    )
                    .ok_or_else(|| at("invalid predicate or unsupported ground contract"))?;
                    let (name, args) = if k { (&c[3], &c[2]) } else { (&c[2], &c[3]) };
                    insert(
                        &mut doc.rules,
                        &c[1],
                        Call {
                            name: reference(name),
                            inputs: args.clone(),
                        },
                    )
                }
                4 | 5 => {
                    let c = if sec == 4 {
                        pair("in case of %N", "%N 의 경우에", s, k)
                    } else {
                        pair("provides %N", "%N (?:을|를) 한다면", s, k)
                    }
                    .ok_or_else(|| at("invalid declaration"))?;
                    current = c[1].clone();
                    insert(
                        if sec == 4 {
                            &mut doc.cases
                        } else {
                            &mut doc.endpoints
                        },
                        &current,
                        vec![],
                    )
                }
                7 => {
                    let c = pair(
                        "System %N runs for at most ([0-9]+) ticks",
                        "%N 시스템은 최대 ([0-9]+)틱 동안",
                        s,
                        k,
                    )
                    .ok_or_else(|| at("invalid system"))?;
                    let limit = c[2]
                        .parse::<usize>()
                        .ok()
                        .filter(|n| *n > 0 && *n <= isize::MAX as usize)
                        .ok_or_else(|| at("invalid tick limit"))?;
                    current = c[1].clone();
                    insert(
                        &mut doc.systems,
                        &current,
                        System {
                            limit,
                            ..Default::default()
                        },
                    )
                }
                _ => {
                    doc.internal
                        .push(internal::parse(s, k).map_err(|e| at(&e))?);
                    current = doc.internal.len().to_string();
                    Ok(())
                }
            };
            result.map_err(|e| at(&e))?;
        } else {
            if sec == 4 && k && line.starts_with("    ") && line.trim_start().starts_with("- ") {
                let text = &line.trim_start()[2..];
                if text.starts_with("~~") && text.ends_with("~~") {
                    continue;
                }
                let edge = doc
                    .cases
                    .get_mut(&current)
                    .and_then(|lines| lines.last_mut())
                    .ok_or_else(|| at("missing edge"))?;
                edge.rates.push(text.into());
                continue;
            }
            if let Some(property) = line.strip_prefix("  - ") {
                if sec != 4 || !numbers.is_empty() || !doc.cases.contains_key(&current) {
                    return Err(at("expected properties before the numbered case body"));
                }
                if property.starts_with("~~") && property.ends_with("~~") {
                    continue;
                }
                let opt = doc.options.entry(current.clone()).or_default();
                if let Some(m) =
                    captures(r"이전 *판정을 ([0-9]+)% 유지한다[.]", property).filter(|_| k)
                {
                    if !retained.insert(current.clone()) {
                        return Err(at("duplicate retention"));
                    }
                    opt.retention = percent(&m[1], 100).map_err(at)?;
                    continue;
                }
                let paths = doc.option_paths.entry(current.clone()).or_default();
                case_property(opt, paths, property, k).map_err(at)?;
                continue;
            }
            let c = captures(r"( +)([1-9][0-9]*)\. (.+)", line)
                .ok_or_else(|| at("expected list item"))?;
            let d = c[1].len() / 2;
            if current.is_empty()
                || c[1].len() % 2 != 0
                || d > numbers.len() + 1
                || sec != 5 && d != 1
            {
                return Err(at("invalid body indentation"));
            }
            numbers.resize(d, 0usize);
            numbers[d - 1] += 1;
            if c[2] != numbers[d - 1].to_string() {
                return Err(at("nonconsecutive step number"));
            }
            if c[3].starts_with("~~") && c[3].ends_with("~~") {
                continue;
            }
            if sec == 7 {
                let system = doc
                    .systems
                    .get_mut(&current)
                    .ok_or_else(|| at("missing system"))?;
                if let Some(m) =
                    pair("judge %N", "%N 판정한다", &c[3], k).filter(|_| system.stops.is_empty())
                {
                    system.claims.push(m[1].clone());
                } else if let Some(m) = pair("stop if %N", "%N (?:이)?면 종료한다", &c[3], k)
                {
                    system.stops.push(m[1].clone());
                } else {
                    return Err(at("expected judgments followed by stop conditions"));
                }
                continue;
            }
            if sec == 6 {
                if c[3].starts_with("for each ")
                    || c[3].ends_with("에 대하여")
                    || c[3].ends_with("is required")
                    || c[3].ends_with("필수다")
                {
                    return Err(at("expected internal action"));
                }
                doc.internal
                    .last_mut()
                    .ok_or_else(|| at("missing internal declaration"))?
                    .lines
                    .push(Line {
                        rates: vec![],
                        number,
                        depth: d,
                        text: c[3].clone(),
                    });
                continue;
            }
            let groups = if sec == 4 {
                &mut doc.cases
            } else {
                &mut doc.endpoints
            };
            groups
                .get_mut(&current)
                .ok_or_else(|| at("missing declaration"))?
                .push(Line {
                    rates: vec![],
                    number,
                    depth: d,
                    text: c[3].clone(),
                });
        }
    }
    if doc.subject.is_empty() {
        return Err("missing subject".into());
    }
    if (sections.iter().any(|i| i % 8 == 7) && doc.systems.is_empty())
        || doc
            .systems
            .values()
            .any(|s| s.claims.is_empty() || s.stops.is_empty())
    {
        return Err("systems require claims and stops".into());
    }
    Ok(doc)
}

fn case_property(
    opt: &mut toulmin::EvalOption,
    paths: &mut [Vec<String>; 2],
    text: &str,
    ko: bool,
) -> Result<(), &'static str> {
    if text
        == if ko {
            "순환 가능하다."
        } else {
            "Cycles are allowed."
        }
    {
        if opt.method == toulmin::EvalMethod::Recursive {
            return Err("duplicate cycle permission");
        }
        opt.method = toulmin::EvalMethod::Recursive;
        return Ok(());
    }
    let m = pair(
        r"(Alpha|Exponent) is (?:([0-9]+(?:\.[0-9]+)?)|ctx%L(?:%L)?)\.",
        r"(알파는|지수는) (?:([0-9]+(?:\.[0-9]+)?)|맥락%L(?:%L)? ?)이다\.",
        text,
        ko,
    )
    .ok_or("invalid case property")?;
    let slot = if matches!(m[1].as_str(), "Alpha" | "알파는") {
        &mut opt.alpha
    } else {
        &mut opt.n
    };
    let path = &mut paths[usize::from(matches!(m[1].as_str(), "Exponent" | "지수는"))];
    if *slot != 0.0 || !path.is_empty() {
        return Err("duplicate case property");
    }
    if m[2].is_empty() {
        path.extend(m[3..].iter().filter(|key| !key.is_empty()).cloned());
        return Ok(());
    }
    *slot = m[2]
        .parse::<f64>()
        .ok()
        .filter(|v| v.is_finite() && *v > 0.0)
        .ok_or("expected finite positive decimal")?;
    Ok(())
}

pub(super) fn percent(text: &str, max: u8) -> Result<f64, &'static str> {
    text.parse::<u8>()
        .ok()
        .filter(|x| *x <= max)
        .map(|x| f64::from(x) / 100.)
        .ok_or(if max == 200 {
            "expected 0% through 200%"
        } else {
            "expected 0% through 100%"
        })
}
