# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import html.parser
import pathlib
import re
import sys

HERE = pathlib.Path(__file__).resolve().parent
REFERENCES = {
    "for",
    "popovertarget",
    "commandfor",
    "aria-labelledby",
    "aria-describedby",
    "aria-controls",
    "data-opens",
    "data-closes",
    "data-menu",
    "data-tip",
    "data-subject",
    "data-for",
    "list",
}
CONTROLS = {"input", "select", "textarea"}
VOID = {
    "area",
    "base",
    "br",
    "col",
    "embed",
    "hr",
    "img",
    "input",
    "link",
    "meta",
    "source",
    "track",
    "wbr",
    "line",
    "circle",
    "path",
    "rect",
}
FORBIDDEN = re.compile(
    r"(?<![-\w])(margin|padding|gap|border(?!-(?:collapse|spacing))|border-radius|box-shadow|outline|grid|flex)(-[a-z]+)*\s*:\s*(?![\s0]|none)",
    re.IGNORECASE,
)
INSIDE_A_MARK = {
    "margin-inline-end: 0.4444em;",
    "margin-inline-start: 0.4444em;",
    "margin-inline: 0 var(--choice-end, 0.5em);",
    "border: var(--mark-ring) solid var(--color-mark-ring);",
    "border-radius: 50%;",
    "grid-area: 1 / 1;",
}


class Reader(html.parser.HTMLParser):
    def __init__(self):
        super().__init__()
        self.ids, self.references, self.faults, self.stack, self.headings = (
            {},
            [],
            [],
            [],
            [],
        )
        self.controls, self.labelled = [], set()

    def handle_starttag(self, tag, attrs):
        given = dict(attrs)
        where = f"line {self.getpos()[0]}, <{tag}>"
        if "style" in given:
            self.faults.append(f"{where} has a style of its own")
        if "id" in given:
            if given["id"] in self.ids:
                self.faults.append(f"{where} repeats the id {given['id']}")
            self.ids[given["id"]] = tag
        for name in REFERENCES & given.keys():
            self.references += [
                (where, name, value) for value in (given[name] or "").split()
            ]
        if tag == "label" and "for" in given:
            self.labelled.add(given["for"])
        if tag in CONTROLS and not (
            given.keys() & {"aria-label", "aria-labelledby"}
        ):
            inside = any(open_tag == "label" for open_tag in self.stack)
            self.controls.append((where, given.get("id"), inside))
        if tag == "button" and "type" not in given:
            self.faults.append(f"{where} has no type")
        if re.fullmatch(r"h[1-6]", tag):
            self.headings.append((where, int(tag[1])))
        if tag not in VOID:
            self.stack.append(tag)

    def handle_startendtag(self, tag, attrs):
        self.handle_starttag(tag, attrs)
        if tag not in VOID:
            self.stack.pop()

    def handle_endtag(self, tag):
        if not self.stack or self.stack[-1] != tag:
            self.faults.append(
                f"line {self.getpos()[0]}: </{tag}> closes {self.stack[-1] if self.stack else 'nothing'}"
            )
            if tag in self.stack:
                while self.stack.pop() != tag:
                    pass
        else:
            self.stack.pop()

    def judged(self):
        faults = list(self.faults)
        faults += [
            f"{where}: {name} names {value}, which is not there"
            for where, name, value in self.references
            if value not in self.ids
        ]
        faults += [
            f"{where} has no label"
            for where, name, inside in self.controls
            if not inside and name not in self.labelled
        ]
        faults += [
            f"{value} opens by the pointer alone"
            for value in sorted(
                {
                    value
                    for _, name, value in self.references
                    if name == "data-menu"
                }
                - {
                    value
                    for _, name, value in self.references
                    if name == "popovertarget"
                }
            )
        ]
        level = 0
        for where, now in self.headings:
            if now > level + 1:
                faults.append(f"{where} skips from level {level} to {now}")
            level = now
        return faults


found = []
for path in sorted((HERE / "cases").glob("*.html")):
    reader = Reader()
    reader.feed(path.read_text())
    found += [f"{path.name}, {fault}" for fault in reader.judged()]
for path in sorted((HERE / "fixed").glob("*.css")):
    allowed = INSIDE_A_MARK if path.name == "marks.css" else set()
    found += [
        f"{path.name}, line {number}: {line.strip()}"
        for number, line in enumerate(path.read_text().splitlines(), 1)
        if FORBIDDEN.search(line) and line.strip() not in allowed
    ]
print(
    "\n".join(found)
    or "every reference stands, every control has a name, the fixed layer draws no space, edge or corner but those of the icons and of the node"
)
sys.exit(bool(found))
