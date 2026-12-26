# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import html
import json
import pathlib
import re

HERE = pathlib.Path(__file__).resolve().parent
MONOREPO = HERE.parents[5]
NBSP = "\u00a0"


def escape(text):
    return html.escape(str(text), quote=True)


def slug(text):
    return re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")


def tied(text):
    return re.sub(
        r"(?<=\d) (?=(MiB|MiB/s|Mbit/s|GiB|s|ms|µs|KiB|per second|min|runs)\b)",
        NBSP,
        text,
    )


def icon(name):
    return f'<span class="icon" data-icon="{name}" aria-hidden="true"></span>'


def state(kind, words):
    return f'<span class="state" data-state="{kind}">{icon(kind)}<span class="word">{words}</span></span>'


def percent(value):
    return f"{value:.2f}".rstrip("0").rstrip(".") + "%"


def shown(name):
    return "monadOS" if name == "monados" else name


def disk_results():
    lines = (
        (MONOREPO / "monados/benchmarks/results/disks-server.jsonl")
        .read_text()
        .splitlines()
    )
    return json.loads(lines[-1])["results"]


def disk_tables():
    text = (MONOREPO / "monados/docs/benchmarks/disks-server.md").read_text()
    tables = {}
    for title, body in re.findall(
        r"^## (.+?)\n\n((?:\|.*\n)+)", text, flags=re.MULTILINE
    ):
        rows = [
            [cell.strip() for cell in line.strip().strip("|").split("|")]
            for line in body.splitlines()
        ]
        tables[title] = (rows[0], rows[2:])
    return tables


def runs(groups):
    top = max(value for group in groups for value in group) or 1
    count = sum(len(group) for group in groups)
    slot = 100 / (count + len(groups) - 1)
    place = 0.0
    lines = []
    for group in groups:
        for value in sorted(group):
            height = 100 - 100 * value / top
            lines.append(
                f'<line class="run-small" x1="{percent(place + slot * 0.08)}" x2="{percent(place + slot * 0.92)}" y1="{percent(height)}" y2="{percent(height)}"/>'
            )
            place += slot
        place += slot
    return f'<svg class="runs" aria-hidden="true" focusable="false">{"".join(lines)}</svg>'


def disk_table(layout):
    head, rows = disk_tables()[layout]
    results = disk_results()[layout]
    names = head[2:-2]
    cells = ['<th scope="col">Measure</th>', '<th scope="col">Better</th>']
    cells += [
        f'<th scope="col" class="num">{escape(shown(name))}</th>'
        for name in names
    ]
    cells += [
        '<th scope="col">Every run, lowest first</th>',
        f'<th scope="col" class="num">{escape(head[-2].replace("monados", "monadOS"))}</th>',
        f'<th scope="col" class="num">{escape(head[-1])}</th>',
    ]
    lines = []
    for row in rows:
        measure, better, *values, against, share = row
        samples = results[measure]["samples"]
        body = [f'<th scope="row">{escape(measure)}</th>', f"<td>{better}</td>"]
        body += [
            f'<td class="num">{escape(tied(value))}</td>' for value in values
        ]
        body.append(f"<td>{runs([samples[name] for name in names])}</td>")
        strength = "t-strong" if against != "not clear" else "dim"
        body.append(
            f'<td class="num"><span class="{strength}">{against}</span></td>'
        )
        body.append(f'<td class="num">{share}</td>')
        lines.append(f"<tr>{''.join(body)}</tr>")
    return f"""<div class="table-wrap wide" role="region" aria-label="{escape(layout)}" tabindex="0"><table>
<caption class="unseen">{escape(layout)}: each measure, the median of 3 runs and its difference</caption>
<thead><tr>{"".join(cells)}</tr></thead>
<tbody>
{chr(10).join(lines)}
</tbody></table></div>"""


def layout_tabs(chosen):
    tabs = []
    for title in disk_tables():
        selected = title == chosen
        tabs.append(
            f'<button class="tab" type="button" role="tab" id="tab-{slug(title)}" aria-controls="panel-{slug(title)}" aria-selected="{str(selected).lower()}" tabindex="{0 if selected else -1}">{escape(title)}</button>'
        )
    return "\n".join(tabs)


def layout_panels(chosen):
    panels = []
    for title in disk_tables():
        hidden = "" if title == chosen else " hidden"
        panels.append(
            f'<div class="wide" role="tabpanel" id="panel-{slug(title)}" aria-labelledby="tab-{slug(title)}"{hidden}>\n{disk_table(title)}\n</div>'
        )
    return "\n".join(panels)


def disk_losses():
    text = (MONOREPO / "monados/docs/benchmarks/disks-server.md").read_text()
    section = text.split("## Losses", 1)[1].split("Versions:", 1)[0]
    groups = {}
    for line in re.findall(r"^- (.+)$", section, flags=re.MULTILINE):
        layout, loss = line.split(": ", 1)
        groups.setdefault(layout, []).append(loss)
    parts = []
    for layout, losses in groups.items():
        items = "\n".join(f"<li>{escape(loss)}</li>" for loss in losses)
        parts.append(
            f'<section class="group"><div class="group-head"><h3 class="t-heading">{escape(layout)}</h3></div>\n<ul class="text">\n{items}\n</ul></section>'
        )
    return "\n".join(parts)


def versions():
    text = (MONOREPO / "monados/docs/benchmarks/disks-server.md").read_text()
    line = re.search(r"^Versions: (.+)\.$", text, flags=re.MULTILINE).group(1)
    rows = []
    for pair in line.split(", "):
        name, version = pair.rsplit(" ", 1)
        rows.append(
            f"<div><dt>{escape(name)}</dt><dd><code>{escape(version)}</code></dd></div>"
        )
    return "\n".join(rows)


def median(values):
    ordered = sorted(values)
    return ordered[len(ordered) // 2]


def run_plot(layout, measure, first, second, unit, words):
    samples = disk_results()[layout][measure]["samples"]
    groups = [(name, sorted(samples[name])) for name in (first, second)]
    top = max(max(values) for _, values in groups) * 1.15
    slot = 100 / 7
    marks = ['<line class="scale" x1="0%" x2="100%" y1="100%" y2="100%"/>']
    levels = []
    for index, (name, values) in enumerate(groups):
        start = index * 4 * slot
        for number, value in enumerate(values):
            height = percent(100 - 100 * value / top)
            left, right = (
                percent(start + number * slot + 0.2),
                percent(start + (number + 1) * slot - 0.2),
            )
            strong = ' font-weight="600"' if value == median(values) else ""
            marks.append(
                f'<line class="run" x1="{left}" x2="{right}" y1="{height}" y2="{height}"/>'
            )
            marks.append(
                f'<text x="{left}" y="{height}" dy="-0.6em"{strong}>{value:g}</text>'
            )
        marks.append(
            f'<text x="{percent(start + 0.2)}" y="{percent(100 - 100 * values[0] / top)}" dy="1.6em">{escape(shown(name))}</text>'
        )
        levels.append(100 - 100 * median(values) / top)
    middle = percent(3.5 * slot)
    marks.append(
        f'<line class="step" x1="{percent(3 * slot)}" x2="{middle}" y1="{percent(levels[0])}" y2="{percent(levels[0])}"/>'
    )
    marks.append(
        f'<line class="step" x1="{middle}" x2="{middle}" y1="{percent(levels[0])}" y2="{percent(levels[1])}"/>'
    )
    marks.append(
        f'<line class="step" x1="{middle}" x2="{percent(4 * slot)}" y1="{percent(levels[1])}" y2="{percent(levels[1])}"/>'
    )
    marks.append(
        f'<svg x="{middle}" y="{percent(levels[1])}" class="corner"><circle class="corner-node" r="8"/></svg>'
    )
    return f"""<figure class="plot wide" data-plot="runs">
<svg role="img" aria-label="{escape(words)}">
{chr(10).join(marks)}
</svg>
<p class="plot-x"><span>0 {unit}, lowest first</span><span>less is better, 3 runs each</span></p>
<figcaption>{escape(words)}</figcaption>
</figure>"""


STATES = [
    ("at rest", "", ""),
    ("hover", ' data-force="hover"', ""),
    ("pressed", ' data-force="hover pressed"', ""),
    ("focus", ' data-force="focus"', ""),
    ("disabled", "", " disabled"),
]


def specimen(title, cells):
    body = "\n".join(
        f'<div class="field"><span class="label">{escape(name)}</span>{control}</div>'
        for name, control in cells
    )
    return f'<section class="group"><div class="group-head"><h3 class="t-heading">{escape(title)}</h3></div>\n<div class="fields">\n{body}\n</div></section>'


def buttons():
    kinds = [
        ("Button", "btn", "Copy the result", ""),
        ("First button", "btn first", "Compare the runs", ""),
        ("Quiet button", "btn quiet", "Show the log", ""),
        (
            "Button that deletes",
            "btn danger",
            "Delete 23 results",
            icon("delete"),
        ),
        (
            "Button that confirms a deletion",
            "btn danger first",
            "Delete 23 results",
            "",
        ),
    ]
    groups = []
    for title, classes, words, drawing in kinds:
        groups.append(
            specimen(
                title,
                [
                    (
                        name,
                        f'<button class="{classes}" type="button"{force}{off}>{drawing}<span class="word">{words}</span></button>',
                    )
                    for name, force, off in STATES
                ],
            )
        )
    groups.append(
        specimen(
            "Button of an icon alone",
            [
                (
                    name,
                    f'<button class="btn icon-only" type="button"{force}{off}>{icon("close")}<span class="word">Close</span></button>',
                )
                for name, force, off in STATES
            ],
        )
    )
    return "\n".join(groups)


def choices():
    groups = []
    for title, kind, attributes in [
        ("One of many", "ring", 'type="radio"'),
        ("Yes or no", "tick", 'type="checkbox"'),
        ("On or off", "switch", 'type="checkbox" role="switch"'),
    ]:
        for chosen, suffix in [("", "not chosen"), (" checked", "chosen")]:
            cells = []
            for name, force, off in STATES:
                group = (
                    f' name="{kind}-{slug(suffix)}-{slug(name)}"'
                    if kind == "ring"
                    else ""
                )
                cells.append(
                    (
                        name,
                        f'<label class="opt"><input class="{kind}" {attributes}{group}{chosen}{force}{off}><span class="word">Keep every sample</span></label>',
                    )
                )
            cells.append(
                (
                    "in error",
                    f'<label class="opt"><input class="{kind}" {attributes} aria-invalid="true" aria-describedby="{kind}-{slug(suffix)}-error"{chosen}><span class="word">Keep every sample</span></label><p class="error" id="{kind}-{slug(suffix)}-error">{icon("error")}<span class="word">There is no room for the samples: 209 MiB are free.</span></p>',
                )
            )
            groups.append(specimen(f"{title}, {suffix}", cells))
    return "\n".join(groups)


def entries():
    states = STATES + [
        ("read only", "", " readonly"),
        ("in error", "", ' aria-invalid="true"'),
        ("in error, read only", "", ' readonly aria-invalid="true"'),
    ]
    groups = []
    for title, make in [
        (
            "Text field",
            lambda name, more: (
                f'<input class="in" aria-label="Host name, {name}" value="atlas"{more}>'
            ),
        ),
        (
            "Text area",
            lambda name, more: (
                f'<textarea class="area" rows="3" aria-label="Note, {name}"{more}>Rebuilt after the second disk was replaced.</textarea>'
            ),
        ),
    ]:
        cells = []
        for name, force, off in states:
            error = (
                f'<p class="error">{icon("error")}<span class="word">Another machine is already called “atlas”.</span></p>'
                if "error" in name
                else ""
            )
            cells.append((name, make(name, force + off) + error))
        groups.append(specimen(title, cells))
    groups.append(
        specimen(
            "Empty text field",
            [
                (
                    name,
                    f'<input class="in" aria-label="Host name, empty, {name}" placeholder="atlas"{force}{off}>',
                )
                for name, force, off in STATES
            ],
        )
    )
    groups.append(
        specimen(
            "Choice from a list, native",
            [
                (
                    name,
                    f'<span class="choice"><select class="select" aria-label="Role, {name}"{force}{off}><option>Workstation</option><option>Server</option></select>{icon("expand")}</span>',
                )
                for name, force, off in STATES
                + [("in error", "", ' aria-invalid="true"')]
            ],
        )
    )
    return "\n".join(groups)


def sets():
    segments = "".join(
        f'<label class="seg-item" data-control{force}><input type="radio" name="seg"{more}><span class="word">{words}</span></label>'
        for words, force, more in [
            ("Fast", "", " checked"),
            ("Balanced", ' data-force="hover"', ""),
            ("Saving", ' data-force="hover pressed"', ""),
            ("Quiet", ' data-force="focus"', ""),
            ("Slow", "", ""),
            ("Off", "", " disabled"),
        ]
    )
    tabs = "".join(
        f'<button class="tab" type="button" role="tab" aria-selected="{str(chosen).lower()}" tabindex="{0 if chosen else -1}"{more}>{words}</button>'
        for words, chosen, more in [
            ("Overview", True, ""),
            ("Disks", False, ' data-force="hover"'),
            ("Network", False, ' data-force="focus"'),
            ("Keyboard", False, ' data-force="hover pressed"'),
            ("Start", False, ""),
            ("Secrets", False, " disabled"),
        ]
    )
    rows = "".join(
        f'<li class="row" role="option" tabindex="{0 if chosen else -1}" aria-selected="{str(chosen).lower()}"{more}><span class="word">{words}</span></li>'
        for words, chosen, more in [
            ("One NVMe", False, ""),
            ("Two NVMe, the system", True, ""),
            ("Two NVMe, the fast data", False, ' data-force="hover"'),
            (
                "One NVMe and its partner, an HDD",
                False,
                ' data-force="hover pressed"',
            ),
            ("Three HDDs, the large data", False, ' data-force="focus"'),
            (
                "Three HDDs, the large data on RAID5",
                True,
                ' aria-disabled="true"',
            ),
        ]
    )
    return "\n".join(
        [
            specimen(
                "A set of choices side by side",
                [
                    (
                        "mode",
                        f'<div class="seg" role="radiogroup" aria-label="Mode">{segments}</div>',
                    )
                ],
            ),
            specimen(
                "Tabs",
                [
                    (
                        "parts of a machine",
                        f'<div class="tabs" role="tablist" aria-label="Parts of a machine">{tabs}</div>',
                    )
                ],
            ),
            specimen(
                "Rows to choose from",
                [
                    (
                        "layout",
                        f'<ul class="list" role="listbox" aria-label="Layout">{rows}</ul>',
                    )
                ],
            ),
            specimen(
                "Tags and states",
                [
                    (
                        "tags",
                        '<span class="tag">nixpkgs</span> <span class="tag">aarch64</span>',
                    ),
                    (
                        "states",
                        " ".join(
                            [
                                state("error", "Failed"),
                                state("warning", "Slower"),
                                state("success", "Passed"),
                                state("info", "Queued"),
                            ]
                        ),
                    ),
                ],
            ),
            specimen(
                "Links",
                [
                    (
                        "in a sentence",
                        '<p>The disks are <a href="#">measured in a virtual machine</a>, three times each.</p>',
                    ),
                    (
                        "alone",
                        '<a class="link-alone" href="#">Every benchmark</a>',
                    ),
                ],
            ),
        ]
    )
