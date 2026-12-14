use super::*;

pub(super) struct Trigger {
    label: String,
    nanos: Option<u64>,
    until: String,
    pub lines: Vec<Line>,
}

pub(super) fn parse(s: &str, k: bool) -> Res<Trigger> {
    if let Some(c) = pair("on (.+)", "(.+) 발생 시", s, k) {
        return Ok(Trigger {
            label: c[1].clone(),
            nanos: None,
            until: String::new(),
            lines: vec![],
        });
    }
    let c = pair(
        r"every (\S+)(?: until %N)?",
        r"매 (\S+)마다(?:,? %N 까지)?",
        s,
        k,
    )
    .ok_or("invalid internal trigger")?;
    let mut token = c[1].clone();
    if k {
        for (unit, suffix) in [("초", "s"), ("분", "m"), ("시간", "h")] {
            if let Some(n) = token.strip_suffix(unit) {
                token = format!("{n}{suffix}");
                break;
            }
        }
    }
    Ok(Trigger {
        label: c[1].clone(),
        nanos: Some(duration(&token)?),
        until: c[2].clone(),
        lines: vec![],
    })
}

/// Parse a positive series of duration units with nanosecond precision.
fn duration(s: &str) -> Res<u64> {
    let units = Regex::new(r"^([0-9]+)(?:\.([0-9]+))?(hours?|minutes?|seconds?|ms|us|µs|ns|h|m|s)")
        .unwrap();
    let invalid = || format!("unsupported interval {s:?}");
    let mut rest = s;
    let mut total = 0u64;
    while !rest.is_empty() {
        let c = units.captures(rest).ok_or_else(invalid)?;
        let scale = match &c[3] {
            "h" | "hour" | "hours" => 3_600_000_000_000,
            "m" | "minute" | "minutes" => 60_000_000_000,
            "s" | "second" | "seconds" => 1_000_000_000,
            "ms" => 1_000_000,
            "us" | "µs" => 1_000,
            _ => 1,
        };
        let n = c[1]
            .parse::<u64>()
            .map_err(|_| invalid())?
            .checked_mul(scale)
            .ok_or_else(invalid)?;
        let mut fractional = 0;
        if let Some(frac) = c.get(2) {
            for d in frac.as_str().bytes().rev() {
                fractional = (fractional + u64::from(d - b'0') * scale) / 10;
            }
        }
        total = total
            .checked_add(n)
            .and_then(|n| n.checked_add(fractional))
            .ok_or_else(invalid)?;
        rest = &rest[c[0].len()..];
    }
    if total == 0 || total > i64::MAX as u64 {
        return Err(invalid());
    }
    Ok(total)
}

pub(super) fn emit(docs: &[Document]) -> Res<String> {
    let mut triggers = String::new();
    let mut arms = String::new();
    let mut index = 0;
    for doc in docs {
        for (local, t) in doc.internal.iter().enumerate() {
            let period = t.nanos.map_or("None".into(), |n| {
                format!("Some(std::time::Duration::from_nanos({n}))")
            });
            triggers += &format!("({:?},{:?},{period}),\n", doc.subject, t.label);
            arms += &format!("{index}=>{{\n");
            if !t.until.is_empty() {
                if !doc.known_cases.contains(&t.until) {
                    return Err(format!("unknown until case {}", t.until));
                }
                arms += &format!(
                    "if evaluate({:?},ctx,hosts)?.0>0.0{{return Ok(true)}}\n",
                    t.until
                );
            }
            let owner = format!("internal:{local}");
            let body = emit::body(doc, &owner, &t.lines, 1, &mut 0)?;
            arms += &format!("(||->Result<(),Failure>{{\n{body}}})()?;\nOk(false)\n}}\n");
            index += 1;
        }
    }
    if index == 0 {
        return Ok(String::new());
    }
    Ok(format!(
        r#"
/// Document, event or interval, and optional timer period. Dispatch in declaration order.
pub const INTERNAL: &[(&str,&str,Option<std::time::Duration>)]=&[
{triggers}];
/// Deliver a single event or tick. True means the until condition ended this timer.
#[allow(unused_variables)]
pub fn internal(index:usize,ctx:&dyn Context,hosts:&Registry)->Result<bool,Failure>{{
let root=ctx;
match index{{
{arms}_=>Err(format!("unknown internal trigger {{index}}").into()),
}}
}}
"#
    ))
}

#[test]
fn intervals() {
    assert_eq!(duration("1h30m"), Ok(5_400_000_000_000));
    assert_eq!(duration("1.5seconds"), Ok(1_500_000_000));
    for s in ["7:00", "0s", "1sec", "-1h", "99999999999999999999h"] {
        assert!(duration(s).is_err(), "{s}")
    }
}
