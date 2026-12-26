# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""The counts of the report, from clones, packages and pages already on disk.

python3 -I counts.py <clones> <packages> <llms-tokens.txt of Atlassian> <colours of USWDS>

The last is a folder with settings.scss, which is _settings-color.scss of uswds-core, and
the files of its styles/tokens/color.
"""

import json
import pathlib
import re
import statistics
import sys

CLONES, PACKAGES, SERVED, USWDS = (pathlib.Path(a) for a in sys.argv[1:5])

PAGES = {
    "GOV.UK components": (
        "alphagov_govuk-design-system/src/components",
        "*/index.md",
    ),
    "GOV.UK patterns": (
        "alphagov_govuk-design-system/src/patterns",
        "*/index.md",
    ),
    "GOV.UK brand": (
        "alphagov_govuk-brand-guidelines/src",
        "[!_]*/**/index.md",
    ),
    "Carbon usage, archived": (
        "carbon-design-system_carbon-website/src/pages/components",
        "*/usage.mdx",
    ),
    "GNOME HIG guidelines": (
        "Teams_Design_hig-www/source/guidelines",
        "**/*.rst",
    ),
    "GNOME HIG patterns": ("Teams_Design_hig-www/source/patterns", "**/*.rst"),
    "elementary HIG": ("elementary_hig", "**/*.md"),
    "Codex components": (
        "wikimedia_design-codex/packages/codex-docs/component-demos",
        "*/*.md",
    ),
    "Helsinki components": (
        "City-of-Helsinki_helsinki-design-system/site/src/docs/components",
        "*/index.mdx",
    ),
}

HEADINGS = {
    "Codex components": r"^#+ When (not )?to use",
    "GOV.UK components": r"^## When (not )?to use this component",
    "Carbon usage, archived": r"^#+ When (not )?to use",
    "GNOME HIG patterns": r"^When (Not )?to Use",
}


def words(path):
    text = path.read_text(encoding="utf-8")
    text = re.sub(r"\A---\n.*?\n---\n", "", text, flags=re.DOTALL)
    text = re.sub(r"<[^>]*>|\{\{.*?\}\}|\{%.*?%\}", "", text, flags=re.DOTALL)
    text = re.sub(
        r"^(import .*|\.\. (image|_).*| +:class:.*)$",
        "",
        text,
        flags=re.MULTILINE,
    )
    return len(text.split())


def pages():
    print("pages, median words, shortest, longest")
    for name, (folder, pattern) in PAGES.items():
        files = sorted((CLONES / folder).glob(pattern))
        sizes = [words(f) for f in files]
        if not sizes:
            print(f"  {name}: no file")
            continue
        print(
            f"  {name}: {len(sizes)}, {round(statistics.median(sizes))}, {min(sizes)}, {max(sizes)}"
        )
        if name in HEADINGS:
            use = never = 0
            for f in files:
                found = re.findall(
                    HEADINGS[name],
                    f.read_text(encoding="utf-8"),
                    re.MULTILINE | re.IGNORECASE,
                )
                use += "" in found
                never += any(x for x in found)
            print(
                f"    with 'when to use' {use}, with 'when not to use' {never}"
            )


def primer():
    folder = PACKAGES / "primer-primitives-11.10.1/package"
    source = CLONES / "primer_primitives/src/tokens"
    text = "\n".join(
        f.read_text(encoding="utf-8") for f in sorted(source.rglob("*.json5"))
    )
    print("Primer tokens")
    print(
        f"  $value {len(re.findall(r'[$]value', text))}, $description {len(re.findall(r'[$]description', text))}"
    )
    rules = re.findall(r"\brules:\s*(['\"])(.*?)\1", text, re.DOTALL)
    print(
        f"  org.primer.llm {text.count('org.primer.llm')}, with rules {len(rules)}"
    )
    for name in ("DESIGN_TOKENS_GUIDE.md", "DESIGN_TOKENS_SPEC.md"):
        for f in sorted(folder.rglob(name)):
            for line in f.read_text(encoding="utf-8").splitlines():
                if "bgColor-*-emphasis" in line or line.startswith(
                    "| **attention**"
                ):
                    print(f"  {name}: {line.strip()[:210]}")


def adobe():
    folder = (
        CLONES / "adobe_spectrum-design-data/packages/design-data/guidelines"
    )
    kinds, agents, bare, files = {}, 0, 0, 0
    for f in sorted(folder.glob("*.json")):
        page = json.loads(f.read_text(encoding="utf-8"))
        if "documentBlocks" not in page:
            continue
        files += 1
        for block in page["documentBlocks"]:
            kinds[block["type"]] = kinds.get(block["type"], 0) + 1
            agents += "agents" in block
            if block["type"] == "purpose":
                text = block["content"].strip()
                bare += (
                    text.lower() == page["title"].strip().lower()
                    or len(text.split()) <= 4
                )
    print(
        f"Spectrum guidelines: files {files}, blocks {kinds}, with agents text {agents}"
    )
    print(f"  purpose that is the title, or four words or fewer: {bare}")


def atlassian():
    folder = (
        PACKAGES
        / "atlaskit-tokens-20.17.0/package/dist/esm/artifacts/tokens-raw"
    )

    def theme(name):
        text = (folder / f"{name}.js").read_text(encoding="utf-8")
        pair = r"\"?value\"?:\s*['\"]([^'\"]+)['\"](?:(?!\n\}, \{).)*?\"?cleanName\"?:\s*['\"]([^'\"]+)['\"]"
        return {m[2]: m[1].lower() for m in re.finditer(pair, text, re.DOTALL)}

    light, dark = theme("atlassian-light"), theme("atlassian-dark")
    rows = re.findall(
        r"^\| `([^`]+)` \| ([^|]+) \| ([^|]+) \| [^|]+ \|",
        SERVED.read_text(encoding="utf-8"),
        re.MULTILINE,
    )
    both = [
        (n, a.strip().lower(), b.strip().lower())
        for n, a, b in rows
        if n in light
    ]
    print(
        f"Atlassian llms-tokens.txt against @atlaskit/tokens 20.17.0: rows {len(rows)}, compared {len(both)}"
    )
    print(
        f"  equal in light {sum(a == light[n] for n, a, _ in both)}, in dark {sum(b == dark.get(n) for n, _, b in both)}"
    )
    print(
        f"  different in light or dark {sum(a != light[n] or b != dark.get(n) for n, a, b in both)}"
    )
    for n, a, b in both[:3]:
        print(f"  {n}: served {a} / {b}, package {light[n]} / {dark.get(n)}")


def uswds():
    system = {}
    for f in sorted(USWDS.glob("_*.scss")):
        family, vivid = "", ""
        for line in f.read_text(encoding="utf-8").splitlines():
            if m := re.match(r'\s*"?([a-z-]+)"?: \(', line):
                family, vivid = (family, "v") if m[1] == "vivid" else (m[1], "")
            elif m := re.match(r"\s*(\d+): (#[0-9a-f]+)", line):
                system[f"{family}-{m[1]}{vivid}"] = m[2]
    settings = (USWDS / "settings.scss").read_text(encoding="utf-8")
    theme = dict(
        re.findall(r'\$theme-color-([a-z-]+):\s*"?([a-z0-9-]+)"?', settings)
    )
    site = CLONES / "uswds_uswds-site/_data/tokens/color.yml"
    token, same, other = "", 0, []
    for line in site.read_text(encoding="utf-8").splitlines():
        if m := re.match(r'\s*- token: "?([a-z0-9-]+)', line):
            token = m[1]
        elif m := re.match(r'\s*(default|value): "?([^"\s]+)', line):
            want = (system if m[1] == "value" else theme).get(token)
            if want and want == m[2]:
                same += 1
            elif want:
                other.append(f"{token}: site {m[2]}, package {want}")
    print(
        f"USWDS colours of the site against the package: compared {same + len(other)}, different {len(other)}"
    )
    for line in other:
        print(f"  {line}")


pages()
primer()
adobe()
atlassian()
uswds()
