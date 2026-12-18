export interface Line { property?: boolean; text: string; line: number; children: Line[] }

const names: Record<string, string> = {
  주제: "Subject", 참조: "See", 정의: "Definitions", 규칙: "Rules", 사안: "Cases", 시스템: "Systems", 업무: "Provides", 내부: "Internal",
};
const order = Object.values(names);

export function readSections(source: string): Map<string, Line[]> {
  const sections = new Map<string, Line[]>();
  let section = "", last = -1, fence = "";
  let stack: { indent: number; numbered?: number; children: Line[] }[] = [];
  for (const [i, raw] of source.split(/\r?\n/).entries()) {
    const line = i + 1;
    const marker = raw.match(/^\s*(```+|~~~+)/)?.[1];
    if (marker && !fence) { fence = marker; continue; }
    if (fence) { if (marker?.startsWith(fence)) fence = ""; continue; }
    if (/^#/.test(raw)) {
      const header = raw.trim().match(/^## tango:(.+)$/);
      if (!header) { section = ""; continue; }
      section = Object.hasOwn(names, header[1]) ? names[header[1]] : header[1];
      const index = order.indexOf(section);
      if (index <= last) throw new Error(`line ${line}: unsupported, repeated or unordered section ${section}`);
      last = index;
      sections.set(section, []);
      stack = [{ indent: -1, children: sections.get(section)! }];
      continue;
    }
    if (!section || !raw.trim()) continue;
    const match = /^( *)(-|\d+\.) +(.+)$/.exec(raw.trimEnd());
    if (!match) throw new Error(`line ${line}: unreadable line`);
    const [, spaces, bullet, text] = match;
    if (/^~~.*~~$/.test(text)) continue;
    for (const [, name] of text.matchAll(/`([^`]*)`/g)) {
      if (!name || name.trim() !== name || /\s\s|[\u0000-\u001f]/.test(name)) {
        throw new Error(`line ${line}: invalid name`);
      }
    }
    while (stack.at(-1)!.indent >= spaces.length) stack.pop();
    const parent = stack.at(-1)!;
    const rate = section === "Cases" && parent.indent === 2 && bullet === "-" && [4, 5].includes(spaces.length);
    const property = rate || section === "Cases" && spaces.length === 2 && bullet === "-" && !parent.numbered;
    if (!rate && spaces.length !== parent.indent + (parent.indent < 0 ? 1 : 2) ||
        !property && bullet !== (spaces.length ? ((parent.numbered ?? 0) + 1) + "." : "-")) {
      throw new Error(`line ${line}: invalid indentation or numbering`);
    }
    const children: Line[] = [];
    if (!property) parent.numbered = (parent.numbered ?? 0) + 1;
    parent.children.push({ property, text, line, children });
    stack.push({ indent: spaces.length, children });
  }
  if (sections.has("Cases") && !sections.get("Cases")!.length) throw new Error("empty Cases section");
  const subject = sections.get("Subject") ?? [];
  if (subject.length !== 1 || !/^(?:this document is `[^`]+` of `[^`]+`|이 문서는 `[^`]+` 의 `[^`]+` 이다)$/.test(subject[0].text)) {
    throw new Error("expected one Subject declaration");
  }
  if (!sections.get("Cases")?.length && !sections.get("Provides")?.length && !sections.get("Internal")?.length) {
    throw new Error("expected Cases, Provides or Internal");
  }
  for (const [name, lines] of sections) {
    for (const item of lines) {
      if (Boolean(item.children.length) !== ["Cases", "Systems", "Provides", "Internal"].includes(name)) throw new Error("invalid body at line " + item.line);
    }
  }
  return sections;
}

const quote = (x: unknown) => JSON.stringify(x);

// Produce code from parsed JSON scalars, collection members and ctx paths only.
// Never insert unparsed document fragments into the generated source.
export function specs(source: string, output = false): string[] {
  let rest = source.trim();
  function take(re: RegExp): string {
    const token = re.exec(rest)?.[0];
    if (!token) throw new Error("invalid argument near " + rest);
    rest = rest.slice(token.length).trimStart();
    return token;
  }
  const seen = new Set<string>();
  function value(depth: number): string {
    if (/^(?:ctx|맥락|judgments|판정)\[/.test(rest)) {
      const root = take(/^(?:ctx|맥락|judgments|판정)/);
      const shorthand = root === "judgments" || root === "판정";
      const path: string[] = shorthand ? ["judgments"] : [];
      while (rest.startsWith("[")) {
        take(/^\[/);
        const key = JSON.parse(take(/^"(?:[^"\\]|\\.)*"/));
        if (!key || path.length >= (path[0] === "judgments" ? 3 : 2)) throw new Error("invalid ctx path");
        path.push(key);
        take(/^\]/);
      }
      if (path[0] === "judgments") {
        if (output) throw new Error("judgments is read-only");
        if (path.length === 3 && !["verdict", "results"].includes(path[2])) {
          throw new Error("invalid judgment field " + path[2]);
        }
      }
      if (output) {
        if (seen.has(quote(path))) throw new Error("duplicate output path");
        seen.add(quote(path));
        return quote(path);
      }
      return "new CtxRef(" + quote(path) + ")";
    }
    if (output) throw new Error("expected ctx output path");
    if (rest.startsWith("{")) {
      if (depth > 2) throw new Error("object nesting too deep");
      return "{" + [...pairs(depth)].map(([k, v]) => "[" + quote(k) + "]: " + v).join(", ") + "}";
    }
    if (rest.startsWith("[")) {
      if (depth > 1) throw new Error("nested array");
      take(/^\[/);
      const values: string[] = [];
      while (!rest.startsWith("]")) {
        if (values.length) take(/^,/);
        values.push(value(depth + 1));
      }
      take(/^\]/);
      return "[" + values.join(", ") + "]";
    }
    const literal = JSON.parse(take(/^(?:"(?:[^"\\]|\\.)*"|true|false|null|-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[Ee][-+]?\d+)?)/));
    if (typeof literal === "number" && !Number.isFinite(literal)) throw new Error("nonfinite number");
    return quote(literal);
  }
  function pairs(depth: number): Map<string, string> {
    const fields = new Map<string, string>();
    take(/^\{/);
    while (!rest.startsWith("}")) {
      if (fields.size) take(/^,/);
      const token = take(/^(?:"(?:[^"\\]|\\.)*"|[\p{L}_][\p{L}\d_-]*)/u);
      const key = token.startsWith('"') ? JSON.parse(token) : token;
      if (!key || fields.has(key)) throw new Error("empty or duplicate argument " + key);
      take(/^:/);
      fields.set(key, value(depth + 1));
    }
    take(/^\}/);
    return fields;
  }
  const fields = pairs(0);
  if (rest || !fields.size) throw new Error("invalid argument block " + source);
  return [...fields].map(([k, v]) => output ? `new OutSpec({ name: ${quote(k)}, path: ${v} })` :
    `new InSpec({ name: ${quote(k)}, value: ${v} })`);
}

/** Milliseconds, the unit supported by the host timer. Never round an invalid interval to a 1ms loop. */
export function interval(text: string): number {
  const units = new Map([["ns", .000001], ["us", .001], ["ms", 1], ["s", 1000], ["m", 60000], ["h", 3600000]]);
  let rest = text.replace(/hours?|시간/g, "h").replace(/minutes?|분/g, "m").replace(/seconds?|초/g, "s");
  let ms = 0;
  while (rest) {
    const part = /^(\d+(?:\.\d+)?)(ns|us|ms|s|m|h)/.exec(rest);
    if (!part) throw new Error("unsupported interval: " + text);
    ms += Number(part[1]) * units.get(part[2])!;
    rest = rest.slice(part[0].length);
  }
  if (ms <= 0 || ms > 2147483647 || !Number.isInteger(ms)) throw new Error("invalid timer interval: " + text);
  return ms;
}
