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
