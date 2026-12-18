"""Generate executable Python graph builders and action bodies from a TANGO package."""

from graphlib import TopologicalSorter
from importlib import import_module
import json
import keyword
import re

from toulmin import FuncKind, kind_of, parse_usage
from .grammar import NAME, REF, match, reference, sections, unique
from .statements import body, case, rule, system


def ident(name):
    value = re.sub(r"\W+", "_", name).strip("_")
    if not value.isidentifier() or keyword.iskeyword(value):
        raise ValueError(f"invalid Python name {name!r}")
    return value


def definition(item, ko, path, aliases):
    text = item.text
    if item.children:
        (name,) = match(NAME + (" (?:[은는] )?다음을 뜻한다" if ko else " means"), text)
        fields = {}
        for field in item.children:
            if field.children:
                raise ValueError("unexpected nested definition")
            key, typ = match(
                NAME + " (?:[을를] )?가진다,? 타입 (.+)"
                if ko
                else "has " + NAME + " as (.+)",
                field.text,
            )
            unique(fields, ident(key), typ)
        return name, f"make_dataclass({ident(name)!r}, {list(fields)!r})"
    file_pattern = (
        NAME + r' (?:[은는] )?`JSON list` (?:[을를] )?(".+") 파일에서 읽는다'
        if ko
        else NAME + r' reads `JSON list` from (".+")'
    )
    m = re.fullmatch(file_pattern, text)
    if m:
        name, raw, constructor = (
            m[1],
            (path.parent / json.loads(m[2])).read_text(encoding="utf8").strip(),
            None,
        )
    else:
        syntax = (
            r" (?:[은는] )?(.+?) (?:[을를] )?뜻한다(?:, 타입 " + REF + ")?"
            if ko
            else " means (.+?)(?: as " + REF + ")?"
        )
        name, raw, constructor = match(NAME + syntax, text)
    try:
        value = json.loads(
            raw, parse_constant=lambda s: (_ for _ in ()).throw(ValueError(s))
        )
    except json.JSONDecodeError:
        if raw.startswith(('"', "[")) or "`" in raw:
            raise
        value = raw
    if isinstance(value, float) and not (-float("inf") < value < float("inf")):
        raise ValueError("nonfinite constant")
    if m or isinstance(value, list):
        if (
            not isinstance(value, list)
            or not all(isinstance(s, str) for s in value)
            or constructor
        ):
            raise ValueError("expected a list of strings")
        return name, f"StringListSpec({name!r}, {value!r})"
    if constructor:
        return name, f"self.host[{reference(constructor, aliases)!r}]({value!r})"
    return name, repr(value)


def trigger(text, ko):
    if m := re.fullmatch(r"(.+) 발생 시" if ko else r"on (.+)", text):
        return "on_" + ident(m[1]), None, None
    interval, until = match(
        r"매 (.+?)마다(?:,? " + NAME + " 까지)?"
        if ko
        else "every (.+?)(?: until " + NAME + ")?",
        text,
    )
    units = {
        "초": 1,
        "분": 60,
        "시간": 3600,
        "ms": 0.001,
        "s": 1,
        "m": 60,
        "h": 3600,
        "second": 1,
        "minute": 60,
        "hour": 3600,
    }
    n, unit = match(r"(\d+(?:\.\d+)?)\s*(\w+)", interval)
    seconds = float(n) * units.get(unit if unit in units else unit.removesuffix("s"), 0)
    if not 0 < seconds < float("inf"):
        raise ValueError(f"invalid interval {interval!r}")
    return "tick", seconds, until


class Package:
    def __init__(self):
        self.name = ""
        self.systems, self.configs = {}, {}
        self.rules, self.cases, self.defs, self.actions = {}, {}, {}, {}
        self.names, self.docs = set(), set()

    def add(self, path):
        decoded = sections(path)
        if decoded is None:
            return
        ko, data = decoded
        head = data["Subject"][0]
        if ko:
            package, doc = match(
                "이 문서는 " + NAME + " 의 " + NAME + " 이다", head.text
            )
        else:
            doc, package = match("this document is " + NAME + " of " + NAME, head.text)
        if self.name and self.name != package or doc in self.docs:
            raise ValueError(f"{path}: conflicting package or subject")
        self.name = package
        self.docs.add(doc)
        aliases = {}
        for kind, items in data.items():
            if kind == "Systems" and not items:
                raise ValueError("empty systems section")
            for it in items:
                try:
                    if kind in ("Subject", "See", "Rules") and it.children:
                        raise ValueError("unexpected children")
                    if kind == "See":
                        pattern = (
                            NAME + " (?:[은는] )?" + NAME + " 에서 참조한다"
                            if ko
                            else "see " + NAME + " from " + NAME
                        )
                        unique(aliases, *match(pattern, it.text))
                    elif kind == "Definitions":
                        unique(self.defs, *definition(it, ko, path, aliases))
                    elif kind == "Rules":
                        unique(self.rules, *rule(it.text, ko, aliases))
                    elif kind == "Systems":
                        name, config = system(it, ko)
                        unique(self.systems, (doc, name), config)
                    elif kind == "Cases":
                        (name,) = match(
                            NAME + " 의 경우에" if ko else "in case of " + NAME, it.text
                        )
                        if not it.children:
                            raise ValueError("empty case")
                        unique(self.cases, name, case(it.children, ko, aliases))
                    elif kind in ("Provides", "Internal"):
                        internal = kind == "Internal"
                        interval = until = None
                        if internal:
                            name, interval, until = trigger(it.text, ko)
                            if interval:
                                name += "_" + str(len(self.actions))
                        else:
                            (name,) = match(
                                NAME + " (?:[을를] )?한다면"
                                if ko
                                else "provides " + NAME,
                                it.text,
                            )
                        steps = body(it.children, ko, aliases, internal)
                        unique(self.actions, name, (doc, steps, interval, until))
                except ValueError as exc:
                    raise ValueError(f"{it.where}: {exc}") from exc

    def resolve(self):
        for _, claims, stops in self.systems.values():
            if set(claims + stops) - self.cases.keys():
                raise ValueError("unknown system case")
        dependencies = TopologicalSorter()
        for name, (nodes, edges, options) in self.cases.items():
            targets = []
            if not any(n.role == "rule" for n in nodes.values()):
                raise ValueError(f"{name}: missing general rule")
            for label, n in nodes.items():
                if n.level:
                    raise ValueError(
                        f"{name}: reporting levels are unavailable in the Python engine"
                    )
                if (n.check or n.fn) and label in self.rules:
                    raise ValueError(
                        f"{name}: duplicate predicate declaration for {label}"
                    )
                if n.check:
                    if n.check not in self.cases and "." not in n.check:
                        raise ValueError(f"{name}: unknown case {n.check}")
                    targets.append(n.check)
                elif not n.fn:
                    n.fn, n.terms, n.args = self.rules.get(label, (label, (), {}))
                if any(t not in self.defs for t in n.terms):
                    raise ValueError(f"{name}: undefined backing term")
            dependencies.add(name, *targets)
            for supersede in (False, True):
                if not supersede and options.get("cycles"):
                    _check_recursive(name, nodes, edges)
                    continue
                ordering = TopologicalSorter()
                for src, dst, strength, *_ in edges:
                    if (strength is None) == supersede:
                        ordering.add(src, dst)
                ordering.prepare()
        dependencies.prepare()

    def fn(self, name, args=None, outputs=None, *, action=False):
        if not name.startswith("tangostd/"):
            return f"self.host[{name!r}]"
        m = re.fullmatch(r"tangostd/([a-zA-Z]\w*)\.(\w+)", name)
        if not m:
            raise ValueError(f"invalid function {name}")
        module, symbol = m.groups()
        try:
            entry = import_module("tangostd." + module).Funcs[symbol]
        except (KeyError, AttributeError, ImportError) as exc:
            raise ValueError(f"unavailable registry function {name}: {exc}") from exc
        expected = FuncKind.DO if action else FuncKind.RULE
        if kind_of(entry.fn) != expected:
            raise ValueError(f"{name} is not a {expected.name}")
        usage = parse_usage(entry.usage)
        for values, params in ((args, usage.in_), (outputs, usage.out)):
            keys = {p.name for p in params or []}
            if "*" not in keys and set(values or {}) - keys:
                raise ValueError(f"unknown arguments for {name}: {set(values) - keys}")
        self.names.add(module)
        return f"_std_{module}.Funcs[{symbol!r}].fn"

    def target(self, name):
        if name in self.cases:
            return "self.checking_" + ident(name)
        if "." not in name:
            raise ValueError(f"undeclared case {name!r}")
        return f"self.host[{name!r}]"

    def emit(self):
        self.resolve()
        for fn, terms, args in self.rules.values():
            self.fn(fn, args)
            if any(t not in self.defs for t in terms):
                raise ValueError(f"{fn}: unknown definition")
        lines = [
            "class Program:",
            "    def __init__(self, host=None):",
            "        self.host = {} if host is None else host",
            "        self.graphs = {}",
            "        self.definitions = {}",
        ]
        methods = []
        symbols = {"host", "graphs", "definitions"}
        for name, code in self.defs.items():
            lines.append(f"        self.definitions[{name!r}] = {code}")
        for name, (nodes, edges, options) in self.cases.items():
            method = "checking_" + ident(name)
            if method in symbols:
                raise ValueError(f"colliding case {name}")
            symbols.add(method)
            lines.append(f"        g = self.graphs[{name!r}] = Graph({name!r})")
            refs = {}
            for i, (label, n) in enumerate(nodes.items()):
                ref = refs[label] = f"r{i}"
                fn = self.target(n.check) if n.check else self.fn(n.fn, n.args)
                expr = f"g.{n.role}({fn})"
                for term in n.terms:
                    expr += f".with_spec(self.definitions[{term!r}])"
                for key, value in (n.args or {}).items():
                    expr += f".with_spec(InSpec({key!r}, value={value!r}))"
                if n.quantifier:
                    mode, key, item = n.quantifier
                    expr += f".{mode}({key!r}, {item!r})"
                if n.weight != 1:
                    expr += f".qualifier({n.weight!r})"
                lines.append(f"        {ref} = {expr}")
            for src, dst, strength, support, rates in edges:
                operation = "supports" if support else "attacks"
                link = (
                    f"supersedes({refs[dst]})"
                    if strength is None
                    else f"{operation}({refs[dst]}, {strength!r})"
                )
                lines.append(f"        {refs[src]}.{link}")
                if rates:
                    op, key, bound, default = ("strengthen", "강화", "최대", 2) if "강화" in rates else ("weaken", "약화", "최소", 0)
                    args = rates.get(key, 0), rates.get("회복", 0), rates.get(bound, default)
                    lines.append(f"        {refs[src]}.{op}({refs[dst]}, {args[0]}, {args[1]}, {args[2]})")
            mode = "RECURSIVE" if options.get("cycles") else "MATRIX"
            def option(key):
                value = options.get(key, 1.0)
                if isinstance(value, tuple):
                    return f"_case_number(ctx, {value[0]!r}, {value[1]!r})"
                return repr(value)

            config = (f"EvalOption(method=EvalMethod.{mode}, "
                      f"alpha={option('alpha')}, n={option('n')}, retention={options.get('retention', 0)})")
            self.configs[name] = config
            methods.extend(
                [
                    "",
                    f"    def {method}(self, ctx, backing=None):",
                    f"        return self.graphs[{name!r}].evaluate(ctx, {config})",
                ]
            )
        for name, (doc, steps, interval, until) in self.actions.items():
            method = ident(name)
            if method in symbols:
                raise ValueError(f"colliding endpoint {name}")
            symbols.add(method)
            methods.extend(["", f"    def {method}(self, ctx, backing=None):"])
            if interval:
                methods.extend(
                    ["        while True:", f"            sleep({interval!r})"]
                )
                if until:
                    methods.extend(
                        [
                            f"            if {self.target(until)}(ctx, None)[0] > 0:",
                            "                return",
                        ]
                    )
            methods.append(
                "            root = ctx" if interval else "        root = ctx"
            )
            self.steps(methods, steps, 3 if interval else 2, 0, doc + "." + name, [-1])
        imports = [
            "# Generated by tango gen. Edit the TANGEUL source.",
            "from dataclasses import make_dataclass",
            "from time import sleep",
            "from toulmin import tick, EvalMethod, EvalOption, CtxRef, Graph, InSpec, MapContext, OutSpec, Specs, StringListSpec",
        ]
        imports += [f"import tangostd.{m} as _std_{m}" for m in sorted(self.names)]
        if any(isinstance(v, tuple) for _, _, opts in self.cases.values() for v in opts.values()):
            imports.append("""
def _case_number(ctx, key, sub):
    import math
    v = ctx.get(key)
    if sub is not None:
        v = v.get(sub) if isinstance(v, dict) else None
    if type(v) not in (float, int) or not 0 < v <= 1.7976931348623157e308 or not math.isfinite(v):
        raise ValueError(f"expected a finite positive case option at {key!r}, {sub!r}")
    return float(v)
""")
        code = "\n".join(imports + ["", ""] + lines + methods) + "\n"
        compile(code, "<tango>", "exec")
        return code

    def steps(self, lines, steps, level, depth, owner, ordinal):
        cache = {}
        ctx = "ctx" if not depth else f"ctx{depth}"
        pad = "    " * level
        for step in steps:
            if step[0] == "system":
                key = (owner.rsplit(".", 1)[0], step[1])
                if key not in self.systems:
                    raise ValueError(f"unknown system {step[1]}")
                count, claims, stops = self.systems[key]
                def group(names):
                    return "[" + ", ".join(f"self.graphs[{n!r}]" for n in names) + "]"
                opts = ", ".join(f"{n!r}: {self.configs[n]}" for n in claims + stops)
                lines.extend([
                    pad + f"for _ in range({count}):",
                    pad + f"    stops = tick({ctx}, {group(claims)}, {group(stops)}, {{{opts}}})",
                    pad + "    if any(row.verdict > 0 for row in stops.values()):",
                    pad + "        break",
                ])
                cache.clear()
                continue
            if step[0] == "required":
                lines.extend(
                    [
                        pad + f"if {ctx}.get({step[1]!r}) is None:",
                        pad + f"    raise ValueError({('required: ' + step[1])!r})",
                    ]
                )
                continue
            if step[0] == "each":
                _, key, item, inner = step
                d = depth + 1
                lines.extend(
                    [
                        pad + f"items{d} = {ctx}.get({key!r})",
                        pad + f"if not isinstance(items{d}, (list, tuple)):",
                        pad + f"    raise TypeError({('expected list: ' + key)!r})",
                        pad + f"for i{d}, item{d} in enumerate(items{d}):",
                        pad + f"    ctx{d} = MapContext({ctx})",
                        pad + f"    ctx{d}.set({item!r}, item{d})",
                    ]
                )
                self.steps(lines, inner, level + 1, d, owner, ordinal)
                continue
            _, fn, args, outputs, cond, unless, gate, once = step
            ordinal[0] += 1
            checks = []
            if cond:
                if cond not in cache:
                    var = cache[cond] = f"v{depth}_{len(cache)}"
                    lines.append(pad + f"{var} = {self.target(cond)}({ctx}, None)[0]")
                checks.append(cache[cond] + (" <= 0" if unless else " > 0"))
                if gate:
                    checks.append(f"{cache[cond]} {gate[0]} {gate[1] / 50 - 1!r}")
            if once:
                name = repr(f"once:{owner}#{ordinal[0]}") + "".join(
                    f" + '[' + str(i{i}) + ']'" for i in range(1, depth + 1)
                )
                checks.append(f"root.get({name}) is not True")
            prefix = pad
            if checks:
                lines.append(pad + "if " + " and ".join(checks) + ":")
                prefix += "    "
            params = [f"InSpec({k!r}, value={v!r})" for k, v in args.items()]
            params.extend(f"OutSpec({k!r}, {v.path!r})" for k, v in outputs.items())
            func = self.fn(fn, args, outputs, action=True)
            lines.append(prefix + f"{func}({ctx}, Specs([{', '.join(params)}]))")
            if once:
                lines.append(prefix + f"root.set({name}, True)")


def generate(path, output):
    package = Package()
    files = sorted(path.glob("*.md")) if path.is_dir() else [path]
    for source in files:
        package.add(source)
    if not package.docs:
        raise ValueError(f"{path}: no TANGO documents")
    code = package.emit()
    if output.suffix != ".py":
        output = output / (ident(package.name) + "_tango.py")
    if output.resolve() in (source.resolve() for source in files):
        raise ValueError("cannot overwrite input")
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(code, encoding="utf8")
    return output


def _check_recursive(name, nodes, edges):
    # Supersession does not connect an argument to its claim.
    reverse = {key: set() for key in nodes}
    terminals = set(nodes)
    for src, dst, strength, *_ in edges:
        if strength is not None:
            reverse[dst].add(src)
            terminals.discard(src)
    if len(terminals) != 1 or nodes[next(iter(terminals))].role != "rule":
        raise ValueError(f"{name}: expected one terminal general rule")

    def ancestors(key):
        todo = list(reverse[key])
        seen = set()
        while todo:
            current = todo.pop()
            if current not in seen:
                seen.add(current)
                todo.extend(reverse[current])
        return seen

    if terminals | ancestors(next(iter(terminals))) != set(nodes):
        raise ValueError(f"{name}: closed attack cycle")
    for key, node in nodes.items():
        if node.role == "except_" and key in ancestors(key):
            raise ValueError(f"{name}: exception in attack cycle at {key}")
