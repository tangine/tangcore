"""Normalize the Korean and English rule, case and action forms."""

from dataclasses import dataclass
import math
import re

from toulmin import CtxRef
from .grammar import KEY, NAME, REF, Values, arguments, match, reference, unique

ROLES = {
    "일반": "rule",
    "반박": "counter",
    "예외": "except_",
    "general": "rule",
    "counter": "counter",
    "except": "except_",
}
OPS = {
    "이상": ">=",
    "이하": "<=",
    "미만": "<",
    "초과": ">",
    "at least": ">=",
    "at most": "<=",
    "less than": "<",
    "above": ">",
}


@dataclass
class Node:
    role: str
    fn: str = ""
    check: str = ""
    quantifier: tuple = ()
    terms: tuple = ()
    args: dict | None = None
    weight: float = 1
    level: str = ""


def unit(value):
    if not re.fullmatch(r"[01](?:\.\d{1,4})?", value):
        raise ValueError(f"invalid weight {value}")
    result = float(value)
    if not 0 <= result <= 1:
        raise ValueError("weight must be in [0,1]")
    return result


def rule(text, ko, aliases):
    if ko:
        name, backing, fn = match(
            NAME + r" (?:[은는] )?(?:(.+?) (?:[을를] )?기준으로 하는,? )?"
            r"(?:`[^`]+`(?: 그리고 `[^`]+`)* (?:[을를] )?근거로 하는,? )?"
            + REF
            + " 쓰는 규칙이다",
            text,
        )
    else:
        name, fn, backing = match(
            NAME
            + " uses "
            + REF
            + r"(?: with (.+?))?(?: grounded on `[^`]+`(?: and `[^`]+`)*)?",
            text,
        )
    terms, args = arguments(backing or "")
    return name, (reference(fn, aliases), terms, args)


def percent(value, limit=100):
    n = int(value)
    if n > limit:
        raise ValueError(f"expected 0% through {limit}%")
    return n / 100


def system(item, ko):
    pattern = NAME + r" 시스템은 최대 ([0-9]+)틱 동안" if ko else "System " + NAME + r" runs for at most ([0-9]+) ticks"
    name, count = match(pattern, item.text)
    claims, stops = [], []
    for step in item.children:
        claim = NAME + " 판정한다" if ko else "judge " + NAME
        stop = NAME + " 이?면 종료한다" if ko else "stop if " + NAME
        if step.children:
            raise ValueError("unexpected nested system step")
        if not stops and (m := re.fullmatch(claim, step.text)):
            claims.append(m[1])
        else:
            stops.append(match(stop, step.text)[0])
    if not claims or not stops or not 0 < int(count) <= 2**63 - 1:
        raise ValueError("expected positive tick limit, claims and stops")
    if len(set(claims + stops)) != len(claims + stops):
        raise ValueError("duplicate system case")
    return name, (int(count), claims, stops)


def rates(children, base):
    values = {}
    for child in children:
        m = re.fullmatch(r"틱을 반복할 *수록 ([0-9]+)% (약화|강화|회복)한다\.", child.text)
        bound = re.fullmatch(r"(최소|최대) ([0-9]+)%까지\.?", child.text)
        if child.number or child.children or not (m or bound):
            raise ValueError("invalid tick rate")
        key, val = (m[2], m[1]) if m else (bound[1], bound[2])
        unique(values, key, percent(val, 200 if key == "최대" else 100))
    if "강화" in values and "약화" in values:
        raise ValueError("conflicting rates")
    if "최소" in values and ("약화" not in values or values["최소"] > base):
        raise ValueError("invalid force floor")
    if "최대" in values and ("강화" not in values or values["최대"] < base):
        raise ValueError("invalid force ceiling")
    return values


def edge(text, ko):
    negative = (
        NAME + r" (?:이?면) " + NAME + r" (?:[은는] )?무효다"
        if ko
        else "don't " + NAME + " when " + NAME
    )
    forced = (
        NAME + r" 이?면 " + NAME + r" (?:[을를] )?([\d.]+) ?의 세기로 공격한다"
        if ko
        else NAME + " attacks " + NAME + r" with force ([\d.]+)"
    )
    supersede = (
        NAME + " 이?면 " + NAME + " 배제한다" if ko else NAME + " supersedes " + NAME
    )
    if m := re.fullmatch(negative, text):
        return [(m[1], m[2], 1)] if ko else [(m[2], m[1], 1)]
    if m := re.fullmatch(forced, text):
        return [(m[1], m[2], unit(m[3]))]
    if m := re.fullmatch(supersede, text):
        return [(m[1], m[2], None)]
    chain = r"`[^`]+`(?: > `[^`]+`){2,}"
    if re.fullmatch(
        chain + " 순서로 배제한다" if ko else "supersede in order: " + chain, text
    ):
        names = re.findall(NAME, text)
        return [(a, b, None) for i, a in enumerate(names) for b in names[i + 1 :]]
    return []


def node(text, ko, aliases):
    if ko:
        name, tail, role = match(
            NAME + r" (?:[은는] )?(.*?)(일반|반박|예외) 규칙이다", text
        )
        n = Node(ROLES[role])
        tail = tail.strip()
        if m := re.match(r"가중치 ([\d.]+) 의,? *", tail):
            n.weight, tail = unit(m[1]), tail[m.end() :]
        if m := re.match(r"(실패|검토)[를을] 보고하는,? *", tail):
            n.level, tail = m[1], tail[m.end() :]
        if m := re.fullmatch(
            r"(?:맥락"
            + KEY
            + r" 의 (?:모든 "
            + NAME
            + r" [이가]|"
            + NAME
            + r" 중 하나라도) )?"
            + REF
            + " 판정 쓰는",
            tail,
        ):
            n.check = reference(m[4], aliases)
            if m[1]:
                n.quantifier = ("all" if m[2] else "any", m[1], m[2] or m[3])
        elif tail:
            _, (n.fn, n.terms, n.args) = rule(
                f"`{name}` {tail} 규칙이다", True, aliases
            )
    else:
        name, role, tail, weight, level = match(
            NAME
            + r" is an? (general|counter|except) rule(.*?)(?: qualified ([\d.]+))?(?:, level (fail|review))?",
            text,
        )
        n = Node(ROLES[role], weight=unit(weight or "1"), level=level or "")
        if tail.startswith(" checking "):
            target, mode, item, key = match(
                " checking "
                + REF
                + r"(?: for (all|any) "
                + NAME
                + " in ctx"
                + KEY
                + ")?",
                tail,
            )
            n.check = reference(target, aliases)
            if mode:
                n.quantifier = mode, key, item
        elif tail:
            if not tail.startswith(" using "):
                raise ValueError(f"bad node suffix {tail}")
            _, (n.fn, n.terms, n.args) = rule(
                f"`{name}` uses {tail[7:]}", False, aliases
            )
    if n.quantifier and n.quantifier[2] == "judgments":
        raise ValueError("judgments is read-only")
    return name, n


def required(text, ko):
    expr = NAME + (
        r" (?:[은는] )?필수다(?:, 타입 .+)?" if ko else r" is required(?: as .+)?"
    )
    m = re.fullmatch(expr, text)
    return m[1] if m else None


def _property(child, ko, options):
    if ko and (m := re.fullmatch(r"이전 *판정을 ([0-9]+)% 유지한다\.", child.text)):
        unique(options, "retention", percent(m[1]))
        return
    if child.text == ("순환 가능하다." if ko else "Cycles are allowed."):
        unique(options, "cycles", True)
        return
    ref = ('맥락' if ko else 'ctx') + r'\["([^"]+)"\](?:\["([^"]+)"\])?'
    prefix = r'(알파는|지수는) ' if ko else r'(Alpha|Exponent) is '
    pattern = prefix + r'(?:([0-9]+(?:\.[0-9]+)?)|' + ref + ')' + (r' ?이다\.' if ko else r'\.')
    m = re.fullmatch(pattern, child.text)
    if not m:
        raise ValueError(f"{child.where}: invalid case property {child.text}")
    if m[2] is None:
        value = (m[3], m[4])
    else:
        value = float(m[2])
        if not math.isfinite(value) or value <= 0:
            raise ValueError(f"{child.where}: invalid case property {child.text}")
    unique(options, "alpha" if m[1] in ("알파는", "Alpha") else "n", value)


def case(items, ko, aliases):
    options = {}
    nodes, edges = {}, []
    for child in items:
        if child.children and (not ko or not child.number):
            raise ValueError(f"{child.where}: unexpected case children")
        if not child.number:
            _property(child, ko, options)
            continue
        m = ko and re.fullmatch(NAME + " 이?면 " + NAME + r" (?:[을를] )?([0-9]+)% (지지|반박)한다", child.text)
        links = [(m[1], m[2], percent(m[3]))] if m else edge(child.text, ko)
        if child.children and (not links or links[0][2] is None):
            raise ValueError("tick rates require a signed edge")
        if links:
            for src, dst, force in links:
                edges.append((src, dst, force, bool(m and m[4] == "지지"), rates(child.children, force)))
        elif not required(child.text, ko):
            unique(nodes, *node(child.text, ko, aliases))
    for src, dst, *_ in edges:
        if src not in nodes or dst not in nodes:
            raise ValueError(f"unknown edge {src} -> {dst}")
    return nodes, edges, options


def action(text, ko, aliases):
    args, outputs, gate = {}, {}, None
    if ko:
        m = re.match(
            REF + r" (이?면|[이가] 아니면|확신 (\d+) ?% (이상|이하|미만|초과)이면) ",
            text,
        )
        cond, unless = "", False
        if m:
            cond, unless, text = (
                reference(m[1], aliases),
                m[2].endswith("아니면"),
                text[m.end() :],
            )
            if m[3]:
                gate = OPS[m[4]], int(m[3])
        reader = Values(text)
        once = reader.take("한 번만 ") or reader.take("한번만 ")
        if reader.rest.startswith("{"):
            args = reader.block()
            if not reader.take("으로 "):
                reader.need("로 ")
        ref, rest = match(REF + r" (.+)", reader.rest)
        if rest != "한다":
            reader = Values(rest)
            reader.need("해서 ")
            outputs = reader.block()
            reader.need("에 쓴다")
            if reader.rest:
                raise ValueError(reader.rest)
    else:
        ref, rest = match("do " + REF + r"( .+)?", text)
        reader = Values(rest or "")
        once = reader.rest == "once" or reader.rest.startswith("once ")
        if once:
            reader.need("once")
        if reader.take("with "):
            args = reader.block()
        if reader.take("into "):
            outputs = reader.block()
        cond, unless = "", False
        if reader.rest:
            mode, target, op, percent = match(
                r"(when|unless) "
                + REF
                + r"(?: if (at least|above|at most|less than) (\d+)% certain)?",
                reader.rest,
            )
            cond, unless = reference(target, aliases), mode == "unless"
            if op:
                gate = OPS[op], int(percent)
    if gate and (unless or gate[1] > 100):
        raise ValueError("invalid certainty")
    if any(isinstance(v, CtxRef) and v.path[0] == "judgments" for v in outputs.values()):
        raise ValueError("judgments is read-only")
    if not all(isinstance(v, CtxRef) for v in outputs.values()):
        raise ValueError("output must be a context path")
    return ("do", reference(ref, aliases), args, outputs, cond, unless, gate, once)


def body(items, ko, aliases, internal=False, depth=0):
    if not items:
        raise ValueError("empty body")
    steps = []
    for child in items:
        system_run = NAME + " 시스템을 실행한다" if ko else "execute system " + NAME
        if not child.children and (m := re.fullmatch(system_run, child.text)):
            steps.append(("system", m[1]))
        elif key := required(child.text, ko):
            if depth or internal or child.children:
                raise ValueError("required belongs at endpoint scope")
            steps.append(("required", key))
        elif child.children:
            if internal:
                raise ValueError("each belongs in Provides")
            if ko:
                key, item = match(
                    "맥락" + KEY + " 의 (?:각|모든) " + NAME + " 에 대하여", child.text
                )
            else:
                item, key = match("for each " + NAME + " in ctx" + KEY, child.text)
            if item == "judgments":
                raise ValueError("judgments is read-only")
            steps.append(
                ("each", key, item, body(child.children, ko, aliases, depth=depth + 1))
            )
        else:
            steps.append(action(child.text, ko, aliases))
    return steps
