from io import StringIO
import runpy
import pytest

from tango.cli import main
from toulmin import MapContext

EN = """## tango:Subject
- this document is `Filter` of `demo`

## tango:Cases
- in case of `good`
  1. `positive` is a general rule
- in case of `bad`
  1. `blocked` is a general rule
- in case of `gate`
  1. `pass` is a general rule checking `good` for all `x` in ctx["xs"]
  2. `deny` is an except rule checking `bad` for any `x` in ctx["xs"]
  3. don't `pass` when `deny`

## tango:Provides
- provides `inspect`
  1. `xs` is required
  2. for each `x` in ctx["xs"]
    1. do `copy` with {value: ctx["x"]} into {out: ctx["tmp"]}
    2. for each `y` in ctx["ys"]
      1. do `save` once with {item: [ctx["tmp"], ctx["y"]]} when `good`
"""

KO = """## tango:주제
- 이 문서는 `demo` 의 `Filter` 이다

## tango:사안
- `good` 의 경우에
  1. `positive` 는 일반 규칙이다
- `bad` 의 경우에
  1. `blocked` 는 일반 규칙이다
- `gate` 의 경우에
  1. `pass` 는 맥락["xs"] 의 모든 `x` 가 `good` 판정 쓰는 일반 규칙이다
  2. `deny` 는 맥락["xs"] 의 `x` 중 하나라도 `bad` 판정 쓰는 예외 규칙이다
  3. `deny` 면 `pass` 무효다

## tango:업무
- `inspect` 를 한다면
  1. `xs` 는 필수다
  2. 맥락["xs"] 의 각 `x` 에 대하여
    1. {value: 맥락["x"]} 로 `copy` 해서 {out: 맥락["tmp"]} 에 쓴다
    2. 맥락["ys"] 의 모든 `y` 에 대하여
      1. `good` 면 한 번만 {item: [맥락["tmp"], 맥락["y"]]} 로 `save` 한다
"""


def generate(tmp_path, src, expected=0):
    path = tmp_path / "app.tango.md"
    path.write_text(src)
    err = StringIO()
    assert (
        main(["gen", str(path), "-t", "py", "-o", str(tmp_path)], StringIO(), err)
        == expected
    ), err.getvalue()
    generated = tmp_path / "demo_tango.py"
    if expected:
        assert not generated.exists()
        return
    return runpy.run_path(str(generated))["Program"]


@pytest.mark.parametrize("src", [EN, KO])
def test_nested(tmp_path, src):
    events = []
    p = generate(tmp_path, src)(
        {
            "positive": lambda c, b: (c.get("x") > 0, None),
            "blocked": lambda c, b: (c.get("x") == 9, None),
            "copy": lambda c, b: b.set(c, "out", b.get(c, "value")[0]),
            "save": lambda c, b: events.append(b.get(c, "item")[0]),
        }
    )
    c = MapContext()
    with pytest.raises(ValueError):
        p.inspect(c)
    c.set("ys", [1, 2])
    for xs, expected in [([], 1), ([3, 4], 1), ([1, 9], -1), ([-1, 3], -1)]:
        c.set("xs", xs)
        assert p.checking_gate(c)[0] == expected
    p.inspect(c)
    p.inspect(c)
    assert events == [[3, 1], [3, 2]]
    assert c.get("x") is None and c.get("tmp") is None


@pytest.mark.parametrize(
    "src",
    [
        EN.replace("checking `good`", "checking `gate`"),
        EN.replace("checking `bad`", "checking `other`"),
        EN.replace("2. for each", "3. for each"),
        EN.replace("2. for each", "2. for some"),
        EN.split("## tango:Provides")[0]
        + '  4. for each `x` in ctx["xs"]\n    1. do `save`',
        EN.replace(
            "## tango:Provides\n- provides `inspect`", "## tango:Internal\n- on inspect"
        ),
    ],
)
def test_invalid(tmp_path, src):
    generate(tmp_path, src, 1)


def test_fractional_quantifier_and_failure(tmp_path):
    events = []

    def record(c, b):
        events.append(c.get("x"))
        if len(events) == 2:
            raise ValueError("stop")

    p = generate(tmp_path, EN)(
        {
            "positive": lambda c, b: (c.get("x"), None),
            "blocked": lambda c, b: (-1, None),
            "copy": record,
            "save": lambda c, b: None,
        }
    )
    ctx = MapContext()
    ctx.set("xs", [0.5, 0.25, 0.75])
    ctx.set("ys", [])
    assert p.checking_gate(ctx)[0] == 0.25
    with pytest.raises(ValueError, match="stop"):
        p.inspect(ctx)
    assert events == [0.5, 0.25]


def test_internal_and_certainty(tmp_path, monkeypatch):
    doc = """## tango:Subject
- this document is `clock` of `demo`
## tango:Cases
- in case of `stop`
  1. `ready` is a general rule
## tango:Internal
- on start
  1. do `record` once when `stop` if at least 75% certain
- every 1s until `stop`
  1. do `advance`
"""
    ticks = []
    monkeypatch.setattr("time.sleep", lambda n: ticks.append(n))
    p = generate(tmp_path, doc)(
        {
            "ready": lambda c, b: (c.get("v"), None),
            "record": lambda c, b: ticks.append("event"),
            "advance": lambda c, b: c.set("v", 0.5),
        }
    )
    c = MapContext()
    c.set("v", -1)
    p.on_start(c)
    p.tick_1(c)
    p.on_start(c)
    p.on_start(c)
    assert ticks == [1, 1, "event"]


def test_package_and_typed_definition(tmp_path):
    (tmp_path / "a.tango.md").write_text("""## tango:Subject
- this document is `first` of `demo`
## tango:Definitions
- `roles` means ["buyer", "seller"]
## tango:Rules
- `valid role` uses `matches` with `roles`
## tango:Cases
- in case of `allowed`
  1. `valid role` is a general rule
""")
    (tmp_path / "b.tango.md").write_text("""## tango:Subject
- this document is `second` of `demo`
## tango:Cases
- in case of `gate`
  1. `pass` is a general rule checking `allowed` for all `role` in ctx["roles"]
""")
    assert main(["gen", str(tmp_path), "-o", str(tmp_path)]) == 0
    program = runpy.run_path(str(tmp_path / "demo_tango.py"))["Program"]
    p = program({"matches": lambda c, b: (c.get("role") in b[0].string_list(), None)})
    c = MapContext()
    c.set("roles", ["buyer", "seller"])
    assert p.checking_gate(c)[0] == 1
    c.set("roles", ["seller", "other"])
    assert p.checking_gate(c)[0] == -1


@pytest.mark.parametrize("src,prefix,ctx", [(EN, "judgments", "ctx"), (KO, "판정", "맥락")])
def test_judgment_inputs(tmp_path, src, prefix, ctx):
    recorded = []
    src = src.replace(f'[{ctx}["tmp"], {ctx}["y"]]',
                      f'[{prefix}["good"]["verdict"], {ctx}["judgments"]["good"]["results"]]')
    program = generate(tmp_path, src)({
        "positive": lambda c, b: (1, c.get("x")),
        "blocked": lambda c, b: (-1, None),
        "copy": lambda c, b: b.set(c, "out", b.get(c, "value")[0]),
        "save": lambda c, b: recorded.append(b.get(c, "item")[0]),
    })
    c = MapContext()
    c.set("xs", [1, 2])
    c.set("ys", [0])
    program.inspect(c)
    assert [(score, rows[0].evidence) for score, rows in recorded] == [(1, 1), (1, 2)]
    assert c.get("judgments") is None


@pytest.mark.parametrize("src", [EN, KO])
def test_judgment_output_rejected(tmp_path, src):
    generate(tmp_path, src.replace('["tmp"]', '["judgments"]'), 1)
