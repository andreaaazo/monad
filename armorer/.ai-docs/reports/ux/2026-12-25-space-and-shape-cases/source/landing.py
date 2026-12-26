# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import re

from fragments import MONOREPO, escape, icon, percent, tied

PAGES = MONOREPO / "monados/docs/benchmarks"
ROLES = [
    ("The screen, the sound and Bluetooth", "Yes", "None"),
    ("Wi-Fi", "Yes, fast or saving", "Off: only its own cable"),
    (
        "A way in from another machine",
        "None",
        "SSH, for one person and by key alone",
    ),
    ("Sleep", "Yes, and hibernation if you ask for it", "Never"),
    (
        "Disks",
        "One, and a second one if you want",
        "One or more, and another can join later",
    ),
    (
        "Start",
        "From its system disk, signed by its own keys",
        "From any of its disks, signed by its own keys",
    ),
    (
        "The passphrase of the disks",
        "Typed at the start",
        "On a USB stick, or typed",
    ),
    ("What survives a restart", "Only what is listed", "Only what is listed"),
    ("Journal", "Gone at a restart", "1 GiB and 90 days at most"),
]


def measure(page, name):
    text = (PAGES / f"{page}.md").read_text()
    row = re.search(
        rf"^\| {re.escape(name)} \|(.+)\|$", text, flags=re.MULTILINE
    )
    return [cell.strip() for cell in row.group(1).split("|")]


def measured(page, name, column):
    return tied(measure(page, name)[int(column)])


def start_plot():
    plain, ours = [
        float(cell.split()[0])
        for cell in measure("boot", "Passphrase asked after, median")
    ]
    rows = []
    for words, value in (("NixOS", plain), ("monadOS", ours)):
        rows.append(
            f'<div><dt>{words}</dt><dd><svg class="span" aria-hidden="true" focusable="false"><rect class="bar" x="0" y="25%" width="{percent(100 * value / plain)}" height="50%"/></svg> {value:g}&nbsp;s</dd></div>'
        )
    return f'<figure class="figure"><dl class="facts">{"".join(rows)}</dl><figcaption class="help">From the power on to the passphrase of the disk on the screen. Median of 3 starts, in a virtual machine.</figcaption></figure>'


def role_rows():
    return "\n".join(
        f'<tr><th scope="row">{escape(name)}</th><td>{escape(work)}</td><td>{escape(serve)}</td></tr>'
        for name, work, serve in ROLES
    )


def question(words, *answer):
    return f'<details class="fold"><summary class="row"><span class="word">{escape(words)}</span>{icon("expand")}</summary><div class="text"><p>{" | ".join(answer)}</p></div></details>'


def link_list(title, *names):
    items = "".join(
        f'<li><a href="#">{escape(name)}</a></li>' for name in names
    )
    return f'<nav aria-label="{escape(title)}"><h2 class="t-label">{escape(title)}</h2><ul>{items}</ul></nav>'
