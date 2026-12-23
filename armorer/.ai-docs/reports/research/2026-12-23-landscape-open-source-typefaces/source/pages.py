# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import html
import shutil
import sys
from pathlib import Path
from urllib.parse import quote

if len(sys.argv) != 3:
    raise SystemExit("usage: pages.py <folder of the fonts> <armorer.css>")
ROOT = Path(sys.argv[1]).resolve()
PAGES = ROOT / "pages"

DINISH = "gf/dinish/DINish[slnt,wdth,wght].ttf"
FACES = {
    "DIN Next W1G": [
        ("ref/DINNextW1G-Medium.otf", "500", "normal"),
        ("ref/DINNextW1G-Bold.otf", "700", "normal"),
    ],
    "DINish": [(DINISH, "100 900", "normal")],
    "Barlow": [
        ("gf/barlow/Barlow-Regular.ttf", "400", "normal"),
        ("gf/barlow/Barlow-Medium.ttf", "500", "normal"),
        ("gf/barlow/Barlow-SemiBold.ttf", "600", "normal"),
        ("gf/barlow/Barlow-Bold.ttf", "700", "normal"),
    ],
    "Sofia Sans": [("gf/sofiasans/SofiaSans[wght].ttf", "1 1000", "normal")],
    "IBM Plex Sans": [
        ("gf/ibmplexsans/IBMPlexSans[wdth,wght].ttf", "100 700", "normal")
    ],
    "Overpass": [("gf/overpass/Overpass[wght].ttf", "100 900", "normal")],
    "Tiempos Text": [
        ("ref/TiemposText-Regular.ttf", "400", "normal"),
        ("ref/TiemposText-RegularItalic.ttf", "400", "italic"),
        ("ref/TiemposText-Medium.ttf", "500", "normal"),
        ("ref/TiemposText-Semibold.ttf", "600", "normal"),
    ],
    "Source Serif 4": [
        ("gf/sourceserif4/SourceSerif4[opsz,wght].ttf", "200 900", "normal"),
        (
            "gf/sourceserif4/SourceSerif4-Italic[opsz,wght].ttf",
            "200 900",
            "italic",
        ),
    ],
    "Literata": [
        ("gf/literata/Literata[opsz,wght].ttf", "200 900", "normal"),
        ("gf/literata/Literata-Italic[opsz,wght].ttf", "200 900", "italic"),
    ],
    "IBM Plex Serif": [
        ("gf/ibmplexserif/IBMPlexSerif-Regular.ttf", "400", "normal"),
        ("gf/ibmplexserif/IBMPlexSerif-Italic.ttf", "400", "italic"),
        ("gf/ibmplexserif/IBMPlexSerif-Medium.ttf", "500", "normal"),
    ],
    "Merriweather": [
        (
            "gf/merriweather/Merriweather[opsz,wdth,wght].ttf",
            "300 900",
            "normal",
        ),
        (
            "gf/merriweather/Merriweather-Italic[opsz,wdth,wght].ttf",
            "300 900",
            "italic",
        ),
    ],
    "Noto Serif": [
        ("gf/notoserif/NotoSerif[wdth,wght].ttf", "100 900", "normal"),
        ("gf/notoserif/NotoSerif-Italic[wdth,wght].ttf", "100 900", "italic"),
    ],
    "STIX Two Text": [
        ("gf/stixtwotext/STIXTwoText[wght].ttf", "400 700", "normal"),
        ("gf/stixtwotext/STIXTwoText-Italic[wght].ttf", "400 700", "italic"),
    ],
    "Newsreader": [
        ("gf/newsreader/Newsreader[opsz,wght].ttf", "200 800", "normal"),
        ("gf/newsreader/Newsreader-Italic[opsz,wght].ttf", "200 800", "italic"),
    ],
    "Inter": [
        ("ref/Inter.ttf", "100 900", "normal"),
        ("ref/Inter-Italic.ttf", "100 900", "italic"),
    ],
    "JetBrains Mono": [
        ("ref/JetBrainsMono-Regular.woff2", "400", "normal"),
        ("ref/JetBrainsMono-Medium.woff2", "500", "normal"),
    ],
}
WEIGHTS = {
    "DIN Next W1G": (500, 700),
    "DINish": (630, 780),
    "Barlow": (600, 700),
    "Sofia Sans": (670, 800),
    "IBM Plex Sans": (520, 660),
    "Overpass": (590, 830),
}
OPSZ = {"Source Serif 4": 10}


def font_css():
    rules = []
    for family, files in FACES.items():
        for path, weight, style in files:
            if not (ROOT / path).is_file():
                raise SystemExit(f"missing font: {path}")
            rules.append(
                f"@font-face{{font-family:'{family}';font-weight:{weight};font-style:{style};"
                f"src:url('../{quote(path)}')}}"
            )
    return "\n".join(rules)


BASE = """
*{box-sizing:border-box}
html,body{margin:0}
body{font:400 18px/28px Inter,serif;width:1440px}
.kick{font:500 13px/20px 'JetBrains Mono';color:var(--color-text-secondary);margin:0}
.rule{border-top:1px solid var(--color-border-structure)}
.t{font-family:var(--t);font-weight:var(--w5);margin:0}
.b{font-weight:var(--w7)}
.hero,.section{color:var(--color-text-display)}
.hero{font-size:76px;line-height:84px;letter-spacing:-.02em}
.section{font-size:49px;line-height:56px;letter-spacing:-.005em}
.comp{font-size:31px;line-height:40px}
.group{font-size:25px;line-height:32px}
.kicker{font-size:20px;line-height:24px;letter-spacing:.04em}
.s{font-family:var(--s);margin:0}
.statement{font-size:31px;line-height:44px}
.text{font-size:18px;line-height:28px;font-variation-settings:var(--opsz)}
.caption{font-size:13px;line-height:20px;color:var(--color-text-primary)}
"""


def style(title=None, serif=None):
    out = []
    if title:
        w5, w7 = WEIGHTS[title]
        out.append(f"--t:'{title}';--w5:{w5};--w7:{w7}")
    if serif:
        opsz = OPSZ.get(serif)
        out.append(
            f"--s:'{serif}';--opsz:{chr(39) + 'opsz' + chr(39) + ' ' + str(opsz) if opsz else 'normal'}"
        )
    return html.escape(";".join(out), quote=True)


def page(
    name, body, css="", attrs='data-theme="light" data-context="evidence"'
):
    text = (
        "<!DOCTYPE html>\n"
        f'<html lang="en" {attrs}><head><meta charset="utf-8"><title>{name}</title>'
        '<link rel="stylesheet" href="armorer.css"><link rel="stylesheet" href="fonts.css">'
        f"<style>{BASE}{css}</style></head><body>{body}</body></html>\n"
    )
    (PAGES / f"{name}.html").write_text(text, encoding="utf-8")


def titles():
    cells = "".join(
        f'<div class="cell rule" style="{style(title=t)}">'
        f'<p class="kick">{t} · {WEIGHTS[t][0]} and {WEIGHTS[t][1]}</p>'
        '<h1 class="t b hero">Asked after 7.34 s</h1>'
        '<h2 class="t b section">Reading a boot benchmark</h2>'
        '<h3 class="t group">Three boots, one virtual machine, 2026-12-14</h3>'
        '<h4 class="t kicker">Kernel, firmware, Plymouth</h4></div>'
        for t in WEIGHTS
    )
    page(
        "titles",
        f'<div class="grid">{cells}</div>',
        ".grid{display:grid;grid-template-columns:1fr 1fr;gap:24px 32px;padding:32px 24px}"
        ".cell{padding-top:8px;white-space:nowrap;overflow:hidden}.section{margin:4px 0 10px}.group{margin-bottom:6px}",
    )


SERIFS = [
    "Tiempos Text",
    "Source Serif 4",
    "Literata",
    "IBM Plex Serif",
    "Merriweather",
    "Noto Serif",
    "STIX Two Text",
    "Newsreader",
]


def serifs():
    cells = "".join(
        f'<div class="cell rule" style="{style(serif=s)}"><p class="kick">{s}{" · opsz " + str(OPSZ[s]) + " at 18 px" if s in OPSZ else ""}</p>'
        '<p class="s statement">What the clock measures</p>'
        '<p class="s text">The time goes from the power on to the passphrase of the disk on the screen. '
        "Calling it <i>the time to a usable desktop</i> would change the claim: monados asks after 7.34 s, "
        "the NixOS default after 15 s, a median of 3 boots.</p>"
        '<p class="i">The same words in Inter: the time goes from the power on to the passphrase.</p>'
        '<p class="s caption">Boot benchmark, 2026-12-14. Linux 6.18.68, Plymouth 26.134.222.</p></div>'
        for s in SERIFS
    )
    page(
        "serifs",
        f'<div class="grid">{cells}</div>',
        ".grid{display:grid;grid-template-columns:1fr 1fr 1fr;gap:20px 32px;padding:32px 24px}"
        ".cell{padding-top:8px}.i{margin:8px 0;font-size:16px;line-height:24px}",
    )


SYSTEMS = [
    ("Today", "DIN Next W1G", "Tiempos Text"),
    ("A", "DINish", "Source Serif 4"),
    ("B", "Barlow", "Literata"),
    ("C", "IBM Plex Sans", "IBM Plex Serif"),
    ("D", "Sofia Sans", "Noto Serif"),
    ("E", "DINish", "Literata"),
]


def label(system):
    name, title, serif = system
    return (
        f'<p class="kick">{name} · {title}, Inter, {serif}, JetBrains Mono</p>'
    )


def brand():
    cells = "".join(
        f'<div class="cell" style="{style(s[1], s[2])}">{label(s)}'
        '<h1 class="t b hero">Controlled<br>Performance</h1>'
        '<p class="s statement">I build because I enjoy turning difficult ideas into working systems '
        "that people genuinely use.</p>"
        '<p class="t kicker">Personal portfolio</p></div>'
        for s in SYSTEMS
    )
    page(
        "brand",
        f'<div class="grid">{cells}</div>',
        ".grid{display:grid;grid-template-columns:1fr 1fr}"
        ".cell{padding:24px 40px 40px;border-bottom:1px solid var(--color-border-structure)}"
        ".cell:nth-child(odd){border-right:1px solid var(--color-border-structure)}"
        ".hero{margin:32px 0 24px}.statement{margin-bottom:24px}",
        'data-theme="dark" data-context="brand"',
    )


def evidence_panel(system):
    return (
        f'<div class="cell" style="{style(system[1], system[2])}">{label(system)}'
        '<h1 class="t b section">7.34 s to the passphrase</h1>'
        '<p class="s statement">The clock stops when the disk asks for its passphrase, not when the desktop is ready.</p>'
        '<p class="s text">The time goes from the power on to the passphrase of the disk on the screen. Calling it '
        "<i>the time to a usable desktop</i> would change the claim. The virtual machine has UEFI, and its graphics "
        "card has its driver outside the initrd, as on a real machine.</p>"
        '<h2 class="t group">What was left out</h2>'
        '<p class="i">GRUB is not started: its menu waits for the 2 seconds set in '
        "<code>modules/boot/loader.nix</code>. The other results are compared only with those of the same processor.</p>"
        '<table><thead><tr><th>Passphrase asked after</th><th class="n">Median</th></tr></thead><tbody>'
        '<tr><td>NixOS default</td><td class="n t group">15 s</td></tr>'
        '<tr><td><span class="node"></span>monados</td><td class="n t group">7.34 s</td></tr></tbody></table>'
        '<p class="s caption">Median of 3 boots, 2026-12-14. Linux 6.18.68, Plymouth 26.134.222.</p></div>'
    )


def evidence():
    css = (
        ".grid{display:grid;grid-template-columns:1fr 1fr}"
        ".cell{padding:24px 40px 32px}.cell+.cell{border-left:1px solid var(--color-border-structure)}"
        ".section{margin:20px 0 12px}.statement{margin-bottom:20px}.group{margin:0}.text{margin-bottom:24px}"
        ".i{margin:8px 0 20px}code{font:400 17px/28px 'JetBrains Mono'}"
        "table{width:100%;border-collapse:collapse;margin-bottom:12px}"
        "th{font:500 16px/24px Inter;text-align:left;padding:8px 0;color:var(--color-text-secondary)}"
        "tr{border-bottom:1px solid var(--color-border-structure)}td{padding:8px 0}"
        "th.n,td.n{text-align:right;font-feature-settings:'tnum'}td.n{display:table-cell}"
        ".node{display:inline-block;width:12px;height:12px;border-radius:50%;margin-right:10px;"
        "background:var(--color-mark-node);box-shadow:0 0 0 2px var(--color-mark-ring)}"
    )
    for system in SYSTEMS[1:]:
        page(
            f"evidence-{system[0].lower()}",
            f'<div class="grid">{evidence_panel(SYSTEMS[0])}{evidence_panel(system)}</div>',
            css,
        )


def product():
    rows = [("2026-12-14", "7.34 s", True), ("NixOS default", "15 s", False)]
    body = "".join(
        f'<li class="{"on" if on else ""}"><span class="node"></span><span>{run}</span><span class="m">{value}</span></li>'
        for run, value, on in rows
    )
    cells = "".join(
        f'<div class="cell" style="{style(title=s[1])}">{label(s)}'
        '<p class="t kicker">Boot benchmark</p><h1 class="t comp">Choose a run</h1>'
        f'<ul>{body}</ul><h2 class="t group">This run cannot load</h2>'
        '<p class="i">Its file is not in the folder of the results. Run the benchmark, then try again.</p>'
        '<p class="act"><button class="p">Try again</button><button>Show the folder</button></p></div>'
        for s in SYSTEMS
    )
    page(
        "product",
        f'<div class="grid">{cells}</div>',
        ".grid{display:grid;grid-template-columns:1fr 1fr 1fr}"
        ".cell{padding:20px 28px 28px;border-bottom:1px solid var(--color-border-structure);"
        "border-right:1px solid var(--color-border-structure)}.kick{min-height:40px}"
        ".kicker{margin:16px 0 4px}ul{list-style:none;margin:16px 0 20px;padding:0}"
        "li{display:grid;grid-template-columns:28px 1fr auto;align-items:center;padding:9px 12px;"
        "border-top:1px solid var(--color-border-control)}li:last-child{border-bottom:1px solid var(--color-border-control)}"
        "li.on{background:var(--color-surface-raised);font-weight:600}.node{width:14px;height:14px;border-radius:50%}"
        ".on .node{background:var(--color-mark-node)}.m{font:400 17px/28px 'JetBrains Mono'}.i{margin:6px 0 16px}"
        ".act{margin:0;display:flex;gap:12px}button{font:600 16px/24px Inter;padding:9px 16px;border-radius:2px;"
        "border:1px solid var(--color-border-control);background:var(--color-surface-raised);color:var(--color-text-primary)}"
        "button.p{background:var(--color-action-primary);color:var(--color-text-inverse)}",
        'data-theme="dark" data-context="product"',
    )


XHEIGHT = {
    "Barlow": 0.506,
    "Tiempos Text": 0.53,
    "Source Serif 4": 0.502,
    "Literata": 0.508,
    "IBM Plex Serif": 0.517,
    "Merriweather": 0.555,
    "Noto Serif": 0.537,
}


def weight_test():
    def line(family, tone):
        size = 18 * XHEIGHT["Barlow"] / XHEIGHT[family]
        opsz = (
            f"font-variation-settings:'opsz' {OPSZ[family]};"
            if family in OPSZ
            else ""
        )
        return (
            f'<p style="font-family:{chr(39)}{family}{chr(39)};font-size:{size:.2f}px;{opsz}color:{tone}">'
            "Il 400 &amp; IcyATOMsizedgap lI</p>"
        )

    rows = "".join(
        f'<div class="row"><p class="kick">{f}</p>'
        + "".join(
            line("Barlow", tone) + line(f, tone)
            for tone in ("#353535", "#b9b9b9")
        )
        + "</div>"
        for f in XHEIGHT
        if f != "Barlow"
    )
    page(
        "weight-test",
        f'<div class="grid"><div class="row"><p class="kick">against Barlow 400</p><p>Barlow · Lc 90</p><p>test · Lc 90</p>'
        f"<p>Barlow · Lc 30</p><p>test · Lc 30</p></div>{rows}</div>",
        ".grid{padding:24px}.row{display:grid;grid-template-columns:200px repeat(4,1fr);align-items:baseline;"
        "border-top:1px solid var(--color-border-structure);padding:8px 0}p{margin:0;line-height:28px}",
    )


def evidence_dark():
    for system in SYSTEMS[1:]:
        source = (PAGES / f"evidence-{system[0].lower()}.html").read_text(
            encoding="utf-8"
        )
        dark = source.replace('data-theme="light"', 'data-theme="dark"')
        (PAGES / f"evidence-{system[0].lower()}-dark.html").write_text(
            dark, encoding="utf-8"
        )


LONG_TITLES = {
    "long-titles-1": (
        "dinish barlow sofiasans overpass ibmplexsans saira encodesans titilliumweb suse exo2 "
        "googlesansflex publicsans redditsans"
    ),
    "long-titles-2": (
        "archivo monasans geist instrumentsans schibstedgrotesk zalandosans hankengrotesk commissioner "
        "spacegrotesk radiocanadabig pathwayextreme googlesans barlowsemicondensed"
    ),
}
LONG_SERIFS = {
    "long-serifs-1": (
        "stixtwotext charissil literata ibmplexserif manuale sourceserif4 merriweather notoserif spectral "
        "ptserif faustina domine gelasio robotoserif"
    ),
    "long-serifs-2": (
        "crimsonpro frankruhllibre piazzolla librecaslontext bitter petrona libertinusserif librebaskerville "
        "lora besley newsreader fraunces castoro vollkorn"
    ),
}


def library_file(folder, weight, italic):
    files = sorted((ROOT / "gf" / folder).glob("*.ttf"))
    variable = [
        file
        for file in files
        if "[" in file.name and ("Italic" in file.name) == italic
    ]
    static = {
        400: "Italic" if italic else "Regular",
        500: "Medium",
        700: "Bold",
    }[weight]
    found = variable or [
        file for file in files if file.name.endswith(f"-{static}.ttf")
    ]
    return found[0].relative_to(ROOT).as_posix() if found else None


def library_css(folders, styles):
    rules = []
    for folder in folders:
        for weight, italic in styles:
            path = library_file(folder, weight, italic)
            if path:
                rules.append(
                    f"@font-face{{font-family:'{folder}';font-weight:{weight};"
                    f"font-style:{'italic' if italic else 'normal'};src:url('../{quote(path)}')}}"
                )
    return "".join(rules)


def long_list():
    for name, listed in LONG_TITLES.items():
        folders = listed.split()
        cells = "".join(
            f'<div class="cell rule"><p class="kick">{folder}</p>'
            f"<h1 style=\"font-family:'{folder}'\">Controlled Performance</h1>"
            f"<h2 style=\"font-family:'{folder}'\">Three boots, one virtual machine</h2></div>"
            for folder in ["DIN Next W1G", *folders]
        )
        css = (
            "body{columns:2;column-gap:32px;padding:20px 24px}.cell{padding:6px 0 8px;break-inside:avoid;"
            "white-space:nowrap;overflow:hidden}h1{font-size:49px;line-height:54px;margin:0}"
            "h2{font-size:25px;line-height:32px;font-weight:500;margin:0}"
        )
        page(
            name,
            cells,
            library_css(folders, [(500, False), (700, False)]) + css,
        )
    for name, listed in LONG_SERIFS.items():
        folders = listed.split()
        cells = "".join(
            f'<div class="cell rule"><p class="kick">{folder}</p>'
            f"<h1 style=\"font-family:'{folder}'\">What the clock measures</h1>"
            f"<p style=\"font-family:'{folder}'\">The time goes from the power on to the passphrase of the disk on "
            "the screen. Calling it <i>the time to a usable desktop</i> would change the claim: 7.34 s, "
            "a median of 3 boots.</p></div>"
            for folder in ["Tiempos Text", *folders]
        )
        css = (
            "body{columns:3;column-gap:32px;padding:20px 24px}.cell{padding:6px 0 8px;break-inside:avoid}"
            "h1{font-size:31px;line-height:40px;font-weight:400;margin:0}p{margin:0}"
        )
        page(
            name, cells, library_css(folders, [(400, False), (400, True)]) + css
        )


def letters():
    titles = "".join(
        f'<p class="kick">{family}</p><p class="big" style="font-family:\'{family}\';font-weight:{weights[1]}">'
        "agltfy RGMQ 1234567890 &amp;</p>"
        for family, weights in {
            **WEIGHTS,
            "Inter": (500, 700),
            "JetBrains Mono": (400, 500),
        }.items()
    )
    text_cut = ("Source Serif 4", "Literata", "Merriweather")
    serifs = "".join(
        f'<p class="kick">{family}</p><p class="big" style="font-family:\'{family}\''
        f'{";font-variation-settings:" + chr(39) + "opsz" + chr(39) + " 18" if family in text_cut else ""}">'
        "agfty RGQ 12345 &amp; <i>aefgkvwz</i></p>"
        for family in SERIFS[:6]
    )
    page(
        "letters",
        f'<div class="grid">{titles}{serifs}</div>',
        ".grid{display:grid;grid-template-columns:160px 1fr;align-items:baseline;padding:16px 24px}"
        ".big{font-size:72px;line-height:84px;margin:0;white-space:nowrap}",
    )


def harmony():
    cells = "".join(
        f'<div class="cell" style="{style(s[1], s[2])}">{label(s)}'
        '<h2 class="t group">All 3 boots, firmware included</h2>'
        '<p class="s text">The menu waits for the time set in <code>modules/boot/loader.nix</code>, '
        "and the median of 3 boots is <code>7.34 s</code>.</p>"
        '<p class="i">The menu waits for the time set in <code>modules/boot/loader.nix</code>, '
        "and the median of 3 boots is <code>7.34 s</code>.</p></div>"
        for s in SYSTEMS
    )
    page(
        "harmony",
        f'<div class="grid">{cells}</div>',
        ".grid{display:grid;grid-template-columns:1fr 1fr 1fr}.group{margin:12px 0 4px}.i{margin:8px 0 0}"
        ".cell{padding:20px 24px 24px;border-bottom:1px solid var(--color-border-structure);"
        "border-right:1px solid var(--color-border-structure)}.kick{min-height:40px}"
        "code{font:400 17px/28px 'JetBrains Mono'}",
    )


def main():
    PAGES.mkdir(exist_ok=True)
    shutil.copyfile(sys.argv[2], PAGES / "armorer.css")
    (PAGES / "fonts.css").write_text(font_css() + "\n", encoding="utf-8")
    long_list()
    titles()
    letters()
    serifs()
    brand()
    evidence()
    product()
    harmony()
    weight_test()
    evidence_dark()


main()
