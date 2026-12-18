"""Read ordered TANGEUL Markdown and named argument values without evaluating source."""

from dataclasses import dataclass, field
import json
import re

from toulmin import CtxRef

SECTIONS = "Subject See Definitions Rules Cases Systems Provides Internal".split()
KO = dict(zip("주제 참조 정의 규칙 사안 시스템 업무 내부".split(), SECTIONS))
NAME = r"`([^`]+)`"
REF = r"(`[^`]+`(?:\.`[^`]+`)?)"
KEY = r'\["([^"\\]+)"\]'


@dataclass
class Item:
    text: str
    where: str
    children: list = field(default_factory=list)
    indent: int = -1
    number: int = 0


def sections(path):
    roots, stack = {}, []
    locale = section = fence = None
    for no, raw in enumerate(path.read_text(encoding="utf-8-sig").splitlines(), 1):
        line = raw.expandtabs(4)
        where = f"{path}:{no}"
        if fence:
            if line.strip().startswith(fence):
                fence = None
            continue
        if not section and line.lstrip().startswith(("```", "~~~")):
            fence = line.lstrip()[:3]
            continue
        if re.match(r"^ {0,3}#{1,6} ", line):
            section = None
            m = re.fullmatch(r" {0,3}## tango:(\S+)\s*", line)
            if not m:
                if re.search(r"^#+\s*[Tt]ango\s*:", line.strip()):
                    raise ValueError(f"{where}: malformed section")
                continue
            name = m[1]
            ko = name in KO
            section = KO.get(name, name)
            if section not in SECTIONS or section in roots or locale not in (None, ko):
                raise ValueError(f"{where}: unexpected section {name}")
            if roots and SECTIONS.index(section) < SECTIONS.index(
                next(reversed(roots))
            ):
                raise ValueError(f"{where}: section order")
            locale = ko
            roots[section] = Item(section, where)
            stack = [roots[section]]
            continue
        if not section or not line.strip():
            continue
        m = re.fullmatch(r"( *)(?:-|(\d+)\.) +(.+)", line)
        if not m:
            raise ValueError(f"{where}: expected a list item")
        indent, number, text = len(m[1]), int(m[2] or 0), m[3].strip()
        while stack[-1].indent >= indent:
            stack.pop()
        parent = stack[-1]
        item = Item(text, where, indent=indent, number=number)
        if len(stack) > 64:
            raise ValueError(f"{where}: nesting too deep")
        stack.append(item)
        if text.startswith("~~") and text.endswith("~~"):
            continue
        if parent.children and indent != parent.children[0].indent:
            raise ValueError(f"{where}: inconsistent indentation")
        ordered = parent is not roots[section] and section in (
            "Cases",
            "Systems",
            "Provides",
            "Internal",
        )
        previous = parent.children[-1].number if parent.children else 0
        if section == "Cases" and not previous and m[2] is None:
            ordered = False  # leading case properties use bullets
        if (m[2] is not None) != ordered or (
            ordered and number != previous + 1
        ):
            raise ValueError(f"{where}: wrong list marker or numbering")
        parent.children.append(item)
    if not roots:
        return None
    data = {k: v.children for k, v in roots.items()}
    if len(data.get("Subject", ())) != 1 or not any(data.get(k) for k in SECTIONS[-4:]):
        raise ValueError(f"{path}: expected a subject and cases, endpoints or triggers")
    return locale, data


class Values:
    """Small recursive JSON reader with bare keys and deferred context paths."""

    def __init__(self, text):
        self.rest = text.strip()

    def take(self, token):
        if not self.rest.startswith(token):
            return False
        self.rest = self.rest[len(token) :].lstrip()
        return True

    def need(self, token):
        if not self.take(token):
            raise ValueError(f"expected {token} at {self.rest!r}")

    def value(self, depth=0):
        if depth > 64:
            raise ValueError("value nesting too deep")
        if self.take("{"):
            obj = {}
            if self.take("}"):
                return obj
            while True:
                m = re.match(r"[\w-]+", self.rest)
                if m:
                    key = m[0]
                    self.take(key)
                else:
                    key = self.literal()
                if not isinstance(key, str) or not key or key in obj:
                    raise ValueError(f"invalid or duplicate key {key!r}")
                self.need(":")
                obj[key] = self.value(depth + 1)
                if self.take("}"):
                    return obj
                self.need(",")
        if self.take("["):
            entries = []
            if self.take("]"):
                return entries
            while True:
                entries.append(self.value(depth + 1))
                if self.take("]"):
                    return entries
                self.need(",")
        m = re.match(r'(?:judgments|판정|(?:ctx|맥락)\["judgments"\])' + KEY + "(?:" + KEY + ")?", self.rest)
        if m:
            self.take(m[0])
            if m[2] and m[2] not in ("verdict", "results"):
                raise ValueError("unknown judgment field")
            return CtxRef(["judgments", m[1]] + ([m[2]] if m[2] else []))
        m = re.match(r"(?:ctx|맥락)" + KEY + "(?:" + KEY + ")?", self.rest)
        if m:
            self.take(m[0])
            return CtxRef([k for k in m.groups() if k])
        return self.literal()

    def literal(self):
        v, n = json.JSONDecoder().raw_decode(self.rest)
        if isinstance(v, float) and not (-float("inf") < v < float("inf")):
            raise ValueError("nonfinite number")
        self.rest = self.rest[n:].lstrip()
        return v

    def block(self):
        v = self.value()
        if not isinstance(v, dict) or not v:
            raise ValueError("expected nonempty argument block")
        return v


def match(pattern, text):
    m = re.fullmatch(pattern, text)
    if not m:
        raise ValueError(f"unexpected statement {text!r}")
    return m.groups()


def unique(mapping, name, value):
    if name in mapping:
        raise ValueError(f"duplicate declaration {name!r}")
    mapping[name] = value


def reference(raw, aliases):
    parts = re.findall(NAME, raw)
    if len(parts) == 1:
        return parts[0]
    if parts[0] not in aliases:
        raise ValueError(f"unknown alias {parts[0]}")
    return aliases[parts[0]] + "." + parts[1]


def arguments(text):
    terms, args = [], {}
    src = Values(text)
    while src.rest:
        if src.rest.startswith("{"):
            if args:
                raise ValueError("duplicate backing block")
            args = src.block()
        else:
            m = re.match(NAME, src.rest)
            if not m:
                raise ValueError("expected a term or an argument block")
            term = m[1]
            terms.append(term)
            src.need("`" + term + "`")
        if src.rest and not (src.take("and ") or src.take("그리고 ")):
            raise ValueError("expected another backing term")
    return terms, args
