use super::*;

fn build(src: &str) -> Res<String> {
    compile(vec![syntax::parse(src)?])
}

const SUBJECT: &str = "## tango:Subject\n- this document is `Sample` of `p`\n";
const KO: &str = r#"## tango:주제
- 이 문서는 `sample` 의 `검사` 이다
## tango:참조
- `식` 은 `tangostd/expression` 에서 참조한다
## tango:규칙
- `양수` 는 {value: 맥락["x"], target: 0} 을 기준으로 하는 `식`.`IsGreaterThan` 쓰는 규칙이다
- `금지` 는 {value: 맥락["x"], target: 9} 을 기준으로 하는 `식`.`Equals` 쓰는 규칙이다
## tango:사안
- `정상` 의 경우에
  1. `양수` 는 일반 규칙이다
- `위험` 의 경우에
  1. `금지` 는 일반 규칙이다
- `판정` 의 경우에
  1. `통과` 는 맥락["xs"] 의 모든 `x` 이 `정상` 판정 쓰는 일반 규칙이다
  2. `금지여부` 는 맥락["xs"] 의 `x` 중 하나라도 `위험` 판정 쓰는 예외 규칙이다
  3. `금지여부` 면 `통과` 무효다
## tango:업무
- `검증` 을 한다면
  1. `xs` 는 필수다
  2. 맥락["xs"] 의 각 `x` 에 대하여
    1. `정상` 면 {value: 맥락["x"]} 로 `record` 한다
    2. 맥락["ys"] 의 모든 `y` 에 대하여
      1. `정상` 면 {value: 맥락["y"]} 로 `record` 한다
"#;

#[test]
fn nested_each_and_quantifiers() {
    let generated = build(KO).unwrap();
    assert!(generated.contains(".all(\"xs\",\"x\")?"));
    assert!(generated.contains(".any(\"xs\",\"x\")?"));
    assert_eq!(generated.matches("each(ctx,").count(), 2);
    assert!(generated.contains("tangostd::expression::FUNCS"));
    let collision = KO.replace("금지여부", "금지");
    assert!(build(&collision).unwrap_err().contains("conflicts"));
}

#[test]
fn rules_composition_and_ordered_effects() {
    let graph=build(&format!(r#"{SUBJECT}
## tango:See
- see `e` from `tangostd/expression`
## tango:Rules
- `yes` uses `e`.`IsTrue` with {{value: ctx["user"]["ok"]}}
## tango:Cases
- in case of `good`
  1. `yes` is a general rule qualified 0.8
  2. `no` is a counter rule
  3. `no` attacks `yes` with force 0.5
- in case of `gate`
  1. `pass` is a general rule checking `good` for all `x` in ctx["xs"]
  2. `warning` is an except rule checking `good` for any `y` in ctx["ys"]
  3. don't `pass` when `warning`
## tango:Provides
- provides `run`
  1. `xs` is required
  2. do `record` once with {{a: [{{b: ctx["x"]}}, 2]}} into {{v: ctx["out"]}} when `gate` if at least 75% certain
  3. do `retry` unless `gate`
"#)).unwrap();
    assert!(graph.contains("once:Sample.run#0"));
    assert!(graph.contains("verdict0 >= 0.5"));
    assert_eq!(graph.matches("evaluate(\"gate\",ctx,hosts)").count(), 1);
    assert!(graph.contains("toulmin::OutSpec"));
}

#[test]
fn internal_ticks() {
    for (src,period) in [(format!("{SUBJECT}## tango:Internal\n- on start\n  1. do `save`\n- every 30seconds\n  1. do `push` once"),30),
 (format!("{KO}## tango:내부\n- 시작 발생 시\n  1. `저장` 한다\n- 매 1초마다, `정상` 까지\n  1. 한 번만 `저장` 한다"),1)]{
 let body=build(&src).unwrap();
 assert!(body.contains(&format!("from_nanos({period}000000000)")));
 assert!(body.contains("pub fn internal("));
 }
}

#[test]
fn invalid_statements_are_diagnostic() {
    for tail in [
        "## tango:Cases\n- in case of `a`\n  1. for each `x` in ctx[\"xs\"]",
        "## tango:Cases\n- in case of `a`\n  1. `x` is a general rule checking `a`",
        "## tango:Cases\n- in case of `a`\n  1. `x` is a general rule checking `missing`",
        "## tango:Internal\n- on event\n  1. for each `x` in ctx[\"xs\"]\n    1. do `save`",
        "## tango:Internal\n- every 0s\n  1. do `save`",
        "## tango:Provides\n- provides `a`\n  1. for each `x` in ctx[\"xs\"]",
        "## tango:Provides\n- provides `a`\n  1. do `save` with {a: 1, a: 2}",
        "## tango:Provides\n- provides `a`\n  2. do `save`",
        "## tango:Provides\n- provides `a`\n  1. do `save` into {a: ctx[\"x\"], b: ctx[\"x\"]}",
        "## tango:업무",
    ] {
        assert!(build(&format!("{SUBJECT}{tail}")).is_err(), "{tail}")
    }
}

#[test]
fn package_cross_document_resolution() {
    let a=syntax::parse(&format!("{SUBJECT}## tango:Cases\n- in case of `outer`\n  1. `y` is a general rule checking `inner`")).unwrap();
    let b = syntax::parse(&format!(
        "{}## tango:Cases\n- in case of `inner`\n  1. `x` is a general rule",
        SUBJECT.replace("Sample", "Other")
    ))
    .unwrap();
    assert!(compile(vec![a, b]).unwrap().contains("evaluate(\"inner\""));
}

#[test]
fn nested_once_uses_root_and_inner_to_outer_indexes() {
    let generated = build(
        r#"## tango:Subject
- this document is `Test` of `sample`
## tango:Cases
- in case of `ready`
  1. `info` is required
  2. `ok` is a general rule
## tango:Provides
- provides `twice`
  1. for each `x` in ctx["xs"]
    1. do `record` once with {value: ctx["x"]} when `ready`
    2. for each `y` in ctx["ys"]
      1. do `record` once with {value: ctx["y"]}
"#,
    )
    .unwrap();
    assert!(generated.contains("Test.twice#0"));
    assert!(generated.contains("Test.twice#1"));
    assert!(generated.contains("[{_i2}][{_i1}]"));
    assert_eq!(generated.matches("root.set(once_key").count(), 2);
    assert_eq!(generated.matches("root.get(once_key").count(), 2);
    assert!(!generated.contains("required(ctx, \"info\")"));
}

#[test]
fn judgment_arguments_are_scoped_read_only_and_reuse_case_evaluation() {
    let en = r#"## tango:Subject
- this document is `Scores` of `sample`
## tango:Cases
- in case of `score`
  1. `ok` is a general rule
## tango:Provides
- provides `review`
  1. do `inspect` with {decision: judgments["score"], value: judgments["score"]["verdict"], rows: judgments["score"]["results"]} when `score`
  2. do `inspect` with {decision: judgments["score"], value: judgments["score"]["verdict"], rows: judgments["score"]["results"]} when `score`
- provides `items`
  1. for each `x` in ctx["xs"]
    1. do `inspect` with {decision: judgments["score"], value: judgments["score"]["verdict"], rows: judgments["score"]["results"]} when `score`
"#;
    let ko = r#"## tango:주제
- 이 문서는 `sample` 의 `점수` 이다
## tango:사안
- `score` 의 경우에
  1. `ok` 는 일반 규칙이다
## tango:업무
- `검토` 를 한다면
  1. `score` 면 {decision: 판정["score"], value: 판정["score"]["verdict"], rows: 판정["score"]["results"]} 로 `inspect` 한다
"#;
    for source in [en, ko] {
        let generated = build(source).unwrap();
        assert!(generated.contains("Graph::new(\"score\")"));
        assert!(generated.contains(r#""judgments".into(),"score".into(),"verdict".into()"#));
        assert!(generated.contains(r#""judgments".into(),"score".into(),"results".into()"#));
        assert!(generated.contains(r#""judgments".into(),"score".into()]"#));
    }
    assert_eq!(
        build(en)
            .unwrap()
            .matches("evaluate(\"score\",ctx,hosts)")
            .count(),
        2
    );
    for bad in [
        "judgments[\"score\"]",
        "judgments[\"score\"][\"results\"]",
        "ctx[\"judgments\"]",
        "ctx[\"judgments\"][\"score\"]",
    ] {
        let src = format!(
            "{SUBJECT}## tango:Provides\n- provides `rewrite`\n  1. do `act` into {{x: {bad}}}"
        );
        assert!(build(&src).unwrap_err().contains("read-only"), "{src}");
    }
    assert!(build(&ko.replace("한다\n", "해서 {out: 판정[\"score\"]} 에 쓴다\n")).is_err());
    assert!(build(&en.replace("judgments[\"score\"]", "판정[\"score\"]")).is_err());
    assert!(build(&en.replace("for each `x`", "for each `judgments`")).is_err());
}

#[test]
fn long_judgment_paths_match_short_paths() {
    for (short, long, ko) in [
        (
            r#"judgments["case"]["verdict"]"#,
            r#"ctx["judgments"]["case"]["verdict"]"#,
            false,
        ),
        (
            r#"판정["사안"]["results"]"#,
            r#"맥락["judgments"]["사안"]["results"]"#,
            true,
        ),
    ] {
        let encode = |s: &str| values::arguments(&format!("{{v: {s}}}"), ko, false);
        assert_eq!(encode(short).unwrap(), encode(long).unwrap());
        assert!(values::arguments(&format!("{{v: {long}}}"), ko, true).is_err());
        assert!(encode(&format!(r#"{short}["nested"]"#)).is_err());
    }
    assert!(values::arguments(r#"{v: judgments["case"]["unknown"]}"#, false, false).is_err());
}

#[test]
fn case_properties() {
    let en = r#"## tango:Subject
- this document is `Motion` of `demo`
## tango:Cases
- in case of `advance`
  - Cycles are allowed.
  - Alpha is 1.5.
  - Exponent is 2.
  1. `free` is a general rule
  2. `obstacle` is a counter rule
  3. `noise` is a counter rule
  4. don't `free` when `obstacle`
  5. don't `obstacle` when `noise`
  6. don't `noise` when `obstacle`
"#;
    let ko = r#"## tango:주제
- 이 문서는 `demo` 의 `Motion` 이다
## tango:사안
- `advance` 의 경우에
  - 지수는 2이다.
  - 순환 가능하다.
  - 알파는 1.5이다.
  1. `free` 는 일반 규칙이다
  2. `obstacle` 은 반박 규칙이다
  3. `noise` 는 반박 규칙이다
  4. `obstacle` 이면 `free` 무효다
  5. `noise` 이면 `obstacle` 무효다
  6. `obstacle` 이면 `noise` 무효다
"#;
    let code = build(en).unwrap();
    assert_eq!(code, build(ko).unwrap());
    assert!(code.contains("EvalMethod::Recursive,alpha:1.5,n:2.0"));
    let dynamic = en
        .replace("1.5.", r#"ctx["tune"]["alpha"]."#)
        .replace("is 2.", r#"is ctx["n"]."#);
    let korean = ko
        .replace("1.5이다.", r#"맥락["tune"]["alpha"] 이다."#)
        .replace("2이다.", r#"맥락["n"] 이다."#);
    let generated = build(&dynamic).unwrap();
    assert_eq!(generated, build(&korean).unwrap());
    assert!(generated
        .contains(r#"alpha:case_number(ctx,"tune",Some("alpha"))?,n:case_number(ctx,"n",None)?"#));
    assert!(build(&dynamic.replace("  1.", "  - Alpha is 1.0.\n  1.")).is_err());
    let dag = en
        .split("  5.")
        .next()
        .unwrap()
        .replace("  - Cycles are allowed.\n", "");
    assert!(build(&dag)
        .unwrap()
        .contains("EvalMethod::Matrix,alpha:1.5,n:2.0"));
    for bad in [
        en.replace("  - Cycles are allowed.\n", ""),
        en.replace(
            "  - Cycles are allowed.",
            "  - Cycles are allowed.\n  - Cycles are allowed.",
        ),
        en.replace("1.5.", "1.5.\n  - Alpha is 3."),
        en.replace("1.5.", "0."),
        en.replace("2.\n", "NaN.\n"),
        en.replace("a counter", "an except"),
        en.replace(
            "don't `free` when `obstacle`",
            "don't `noise` when `obstacle`",
        ),
        ko.replace("알파는 1.5이다.", "지수는 1.5이다."),
        format!("{ko}  - 순환 가능하다.\n"),
    ] {
        assert!(build(&bad).is_err(), "{bad}");
    }
}

#[test]
fn systems_in_both_locales() {
    let kr = r#"## tango:주제
- 이 문서는 `robot` 의 `motion` 이다
## tango:사안
- `advance` 의 경우에
  - 알파는 맥락["alpha"] 이다.
  1. `move` 는 일반 규칙이다
- `done` 의 경우에
  1. `finished` 는 일반 규칙이다
- `cancel` 의 경우에
  1. `cancelled` 는 일반 규칙이다
## tango:시스템
- `MNIST` 시스템은 최대 3틱 동안
  1. `advance` 판정한다
  2. `done` 이면 종료한다
  3. `cancel` 이면 종료한다
## tango:업무
- `start` 를 한다면
  1. `MNIST` 시스템을 실행한다
"#;
    let en = r#"## tango:Subject
- this document is `motion` of `robot`
## tango:Cases
- in case of `advance`
  - Alpha is ctx["alpha"].
  1. `move` is a general rule
- in case of `done`
  1. `finished` is a general rule
- in case of `cancel`
  1. `cancelled` is a general rule
## tango:Systems
- System `MNIST` runs for at most 3 ticks
  1. judge `advance`
  2. stop if `done`
  3. stop if `cancel`
## tango:Provides
- provides `start`
  1. execute system `MNIST`
"#;
    let code = build(kr).unwrap();
    assert_eq!(code, build(en).unwrap());
    assert!(code.contains("for _ in 0..3usize"));
    assert!(code.contains("results.values().any(|r|r.verdict>0.0)"));
    for (a, b) in [
        ("3틱", "0틱"),
        ("  2. `done` 이면 종료한다\n  3. `cancel` 이면 종료한다", ""),
        ("`done` 이면", "`advance` 이면"),
        ("`advance` 판정한다", "`move` 한다"),
        ("`done` 이면", "`missing` 이면"),
        ("`MNIST` 시스템을", "`other` 시스템을"),
    ] {
        assert!(build(&kr.replacen(a, b, 1)).is_err(), "{a} -> {b}");
    }
}

#[test]
fn tick_rates_and_bounds() {
    let input = r#"## tango:주제
- 이 문서는 `robot` 의 `motion` 이다
## tango:사안
- `advance` 의 경우에
  - 이전판정을 60% 유지한다.
  1. `move` 는 일반 규칙이다
  2. `free` 는 일반 규칙이다
  3. `obstacle` 는 반박 규칙이다
  4. `free` 면 `move` 를 50% 지지한다
     - 틱을 반복할수록 20% 강화한다.
     - 최대 80%까지
  5. `obstacle` 이면 `move` 를 50% 반박한다
     - 틱을 반복할수록 20% 약화한다.
     - 최소 20%까지
     - 틱을 반복할 수록 10% 회복한다.
- `done` 의 경우에
  1. `finished` 는 일반 규칙이다
## tango:시스템
- `robot` 시스템은 최대 3틱 동안
  1. `advance` 판정한다
  2. `done` 이면 종료한다
## tango:업무
- `start` 를 한다면
  1. `robot` 시스템을 실행한다
"#;
    let code = build(input).unwrap();
    for expected in [
        "retention:0.6",
        ".supports_with_force(&_node0,0.5)",
        ".strengthen(&_node0,0.2,0.0,Some(0.8))",
        ".weaken(&_node0,0.2,0.1,Some(0.2))",
    ] {
        assert!(code.contains(expected), "{expected}");
    }
    let raised = input
        .replace("50% 지지", "100% 지지")
        .replace("최대 80%", "최대 200%");
    assert!(build(&raised)
        .unwrap()
        .contains(".strengthen(&_node0,0.2,0.0,Some(2.0))"));
    for (a, b) in [
        ("60%", "101%"),
        ("최대 80%", "최대 201%"),
        ("50% 지지", "101% 지지"),
        ("20% 강화", "101% 강화"),
        ("20% 약화", "101% 약화"),
        ("10% 회복", "101% 회복"),
        ("최대 80%", "최대 49%"),
        ("최소 20%", "최소 51%"),
        ("최대 80%까지", "틱을 반복할수록 30% 약화한다."),
        ("50% 반박", "110% 반박"),
        ("최대 80%까지", "최소 20%까지"),
        ("최대 80%까지", "틱을 반복할수록 10% 강화한다."),
        (
            "60% 유지한다.",
            "0% 유지한다.\n  - 이전 판정을 0% 유지한다.",
        ),
    ] {
        assert!(build(&input.replacen(a, b, 1)).is_err(), "{a} -> {b}");
    }
}
