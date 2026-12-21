from io import StringIO
import runpy
import pytest

from tangdown.cli import main
from tangine import MapContext

EN = """## tangdown:Subject
- this document is `Filter` of `demo`

## tangdown:Cases
- in case of `good`
  1. `positive` is a general rule
- in case of `bad`
  1. `blocked` is a general rule
- in case of `gate`
  1. `pass` is a general rule checking `good` for all `x` in ctx["xs"]
  2. `deny` is an except rule checking `bad` for any `x` in ctx["xs"]
  3. don't `pass` when `deny`

## tangdown:Provides
- provides `inspect`
  1. `xs` is required
  2. for each `x` in ctx["xs"]
    1. do `copy` with {value: ctx["x"]} into {out: ctx["tmp"]}
    2. for each `y` in ctx["ys"]
      1. do `save` once with {item: [ctx["tmp"], ctx["y"]]} when `good`
"""

KO = """## tangdown:주제
- 이 문서는 `demo` 의 `Filter` 이다

## tangdown:사안
- `good` 의 경우에
  1. `positive` 는 일반 규칙이다
- `bad` 의 경우에
  1. `blocked` 는 일반 규칙이다
- `gate` 의 경우에
  1. `pass` 는 맥락["xs"] 의 모든 `x` 가 `good` 판정 쓰는 일반 규칙이다
  2. `deny` 는 맥락["xs"] 의 `x` 중 하나라도 `bad` 판정 쓰는 예외 규칙이다
  3. `deny` 면 `pass` 무효다

## tangdown:업무
- `inspect` 를 한다면
  1. `xs` 는 필수다
  2. 맥락["xs"] 의 각 `x` 에 대하여
    1. {value: 맥락["x"]} 로 `copy` 해서 {out: 맥락["tmp"]} 에 쓴다
    2. 맥락["ys"] 의 모든 `y` 에 대하여
      1. `good` 면 한 번만 {item: [맥락["tmp"], 맥락["y"]]} 로 `save` 한다
"""


def generate(tmp_path, src, expected=0):
    path = tmp_path / "app.tangdown.md"
    path.write_text(src)
    err = StringIO()
    assert (
        main(["gen", str(path), "-t", "py", "-o", str(tmp_path)], StringIO(), err)
        == expected
    ), err.getvalue()
    generated = tmp_path / "demo_tangdown.py"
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
        EN.split("## tangdown:Provides")[0]
        + '  4. for each `x` in ctx["xs"]\n    1. do `save`',
        EN.replace(
            "## tangdown:Provides\n- provides `inspect`", "## tangdown:Internal\n- on inspect"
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
    doc = """## tangdown:Subject
- this document is `clock` of `demo`
## tangdown:Cases
- in case of `stop`
  1. `ready` is a general rule
## tangdown:Internal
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
    (tmp_path / "a.tangdown.md").write_text("""## tangdown:Subject
- this document is `first` of `demo`
## tangdown:Definitions
- `roles` means ["buyer", "seller"]
## tangdown:Rules
- `valid role` uses `matches` with `roles`
## tangdown:Cases
- in case of `allowed`
  1. `valid role` is a general rule
""")
    (tmp_path / "b.tangdown.md").write_text("""## tangdown:Subject
- this document is `second` of `demo`
## tangdown:Cases
- in case of `gate`
  1. `pass` is a general rule checking `allowed` for all `role` in ctx["roles"]
""")
    assert main(["gen", str(tmp_path), "-o", str(tmp_path)]) == 0
    program = runpy.run_path(str(tmp_path / "demo_tangdown.py"))["Program"]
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

MOTION = EN.split("- in case of")[0] + """- in case of `advance`
  - Cycles are allowed.
  - Alpha is 1.5.
  - Exponent is 2.
  1. `free` is a general rule
  2. `obstacle` is a counter rule
  3. `noise` is a counter rule
  4. don't `free` when `obstacle`
  5. don't `obstacle` when `noise`
  6. don't `noise` when `obstacle`
"""
MOTION_KO = KO.split("- `good`")[0] + """- `advance` 의 경우에
  - 지수는 2이다.
  - 순환 가능하다.
  - 알파는 1.5이다.
  1. `free` 는 일반 규칙이다
  2. `obstacle` 은 반박 규칙이다
  3. `noise` 는 반박 규칙이다
  4. `obstacle` 이면 `free` 무효다
  5. `noise` 이면 `obstacle` 무효다
  6. `obstacle` 이면 `noise` 무효다
"""


@pytest.mark.parametrize("source", [MOTION, MOTION_KO])
def test_case_properties(tmp_path, source):
    def free(c, b):
        return 1., "road"

    def obstacle(c, b):
        return .8, None

    def noise(c, b):
        return .4, None

    p = generate(tmp_path, source)(locals())
    x, y = .8, .4
    for _ in range(100):
        y = max(0, y)
        x, y = (1.5*.8 - y*y) / (1.5 + y*y), (1.5*.4 - x*x) / (1.5 + x*x)
    verdict, evidence = p.checking_advance(MapContext())
    assert verdict == pytest.approx(2 / (1 + x*x/1.5) - 1, abs=1e-11)
    assert evidence == "road"


@pytest.mark.parametrize("bad", [
    MOTION.replace("  - Cycles are allowed.\n", ""),
    MOTION.replace("- Cycles", "1. Cycles"),
    MOTION.replace("1.5.", "0."),
    MOTION.replace("2.\n", "NaN.\n"),
    MOTION.replace("1.5.", "1.5.\n  - Alpha is 3."),
    MOTION.replace("a counter", "an except"),
    MOTION.replace("don't `free` when `obstacle`", "don't `noise` when `obstacle`"),
    MOTION_KO + "  - 순환 가능하다.\n",
    MOTION_KO.replace("알파는 1.5이다.", "지수는 1.5이다."),
])
def test_invalid_case_properties(tmp_path, bad):
    generate(tmp_path, bad, expected=1)


def test_acyclic_options_are_local(tmp_path):
    source = MOTION.split("  5.")[0].replace("  - Cycles are allowed.\n", "")
    source = source.replace("  3. `noise` is a counter rule\n  4.", "  3.")
    plain = source[source.index("- in case of"):].replace("advance", "plain")
    source += plain.replace("  - Alpha is 1.5.\n  - Exponent is 2.\n", "")

    def free(c, b):
        return 1., None

    def obstacle(c, b):
        return .8, None

    p = generate(tmp_path, source)({"free": free, "obstacle": obstacle})
    ctx = MapContext()
    assert p.checking_advance(ctx)[0] == pytest.approx(2 / (1 + .64/1.5) - 1)
    assert p.checking_plain(ctx)[0] == pytest.approx(2 / 1.8 - 1)

@pytest.mark.parametrize("source", [MOTION, MOTION_KO])
def test_context_case_properties(tmp_path, source):
    source = (source.replace("Alpha is 1.5.", 'Alpha is ctx["tune"]["alpha"].')
              .replace("Exponent is 2.", 'Exponent is ctx["n"].')
              .replace("알파는 1.5이다.", '알파는 맥락["tune"]["alpha"] 이다.')
              .replace("지수는 2이다.", '지수는 맥락["n"] 이다.'))
    obj = generate(tmp_path, source)({name: lambda c, b, v=v: (v, None)
                                    for name, v in zip(["free","obstacle","noise"], [1.,.8,.4])})
    ctx = MapContext()
    with pytest.raises(ValueError):
        obj.checking_advance(ctx)
    ctx.set("tune", {"alpha": 1.5})
    for n in [1, 2, 1]:
        ctx.set("n", n)
        x, y = .8, .4
        for _ in range(100):
            x,y = (1.5*.8 - max(0,y)**n)/(1.5 + max(0,y)**n), (1.5*.4 - max(0,x)**n)/(1.5 + max(0,x)**n)
        assert obj.checking_advance(ctx)[0] == pytest.approx(2/(1+x**n/1.5)-1)
    for bad in [0, -1, True, "2", float("nan"), float("inf")]:
        ctx.set("n", bad)
        with pytest.raises(ValueError):
            obj.checking_advance(ctx)
