# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The rival of the tie: the claim against the seam, and the step inside the chart."""

import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent))

import build  # noqa: E402
import shape  # noqa: E402
from tokens import css, medium  # noqa: E402

SEAM = 1152
pieces = json.loads((build.HERE / "pieces.json").read_text())
tokens = medium("slide")
for name in ("slide-water", "slide-dry"):
    piece = pieces[name]
    slot = shape.Slot(
        thing=1752, height=540, gutter=0, group=0, text=36, tie=2, run=9
    )
    field = shape.FIELDS[piece["shape"]["of"]]
    groups = []
    for who, title in (("timer", "Timer"), ("soil", "Controller")):
        level = shape.DATA[piece["shape"]["of"]][who]
        groups.append(
            shape.Group(
                tuple(b[who][field[0]] for b in shape.BEDS),
                level,
                (title, f"{shape.nearest(level + 1e-9, field[2])} {field[1]}"),
            )
        )
    first, second = groups
    wide, scale = (1752 - 96) / 2, 480 / max(*first.runs, *second.runs)
    left, right = wide + 48, wide + 96
    ys = [540 - round(g.level * scale) for g in groups]
    body = shape.rect("level", 0, 538, 1752, 2)
    body += (
        shape.rect("ink", 0, ys[0], left, 3)
        + shape.rect("ink", left - 1, min(ys), 3, abs(ys[0] - ys[1]) + 3)
        + shape.rect("ink", left, ys[1], 1752 - left, 3)
    )
    body += shape.draw_runs(first, 0, wide, slot, scale) + shape.draw_runs(
        second, right, wide, slot, scale
    )
    body += shape.beside(first, 0, wide, slot, scale) + shape.beside(
        second, right, wide, slot, scale
    )
    body += shape.words(
        (piece["shape"]["zero"],),
        1752,
        540 - (shape.LIFT + shape.CAP) * 36,
        36,
        "end",
    )
    body += f'<circle cx="{left + 0.5}" cy="{ys[1] + 1}" r="15" class="dot"/>'
    svg = f'<svg width="1752" height="540" viewBox="0 0 1752 540">{body}</svg>'
    (build.HERE / f"trial-seam-{name}.html").write_text(
        f'<!doctype html><html lang="en" data-theme="light"><meta charset="utf-8"><link rel="stylesheet" href="tokens/armorer.css"><link rel="stylesheet" href="system.css">'
        f"<style>{css(tokens)} .s text{{font:400 36px/1 Inter;fill:var(--color-text-primary)}} .ink{{fill:var(--color-text-primary)}} .dot{{fill:#B184FF;stroke:var(--color-text-primary);stroke-width:3}}"
        f".c{{position:absolute;right:{1920 - SEAM + 28}px;top:79px;font:500 277px/1 Barlow;letter-spacing:-5px;word-spacing:-24px;color:var(--color-text-display);line-height:194px}}"
        f".p{{position:absolute;left:{SEAM}px;top:69px;margin:0;font:400 36px/56px Inter;color:var(--color-text-primary)}} .s{{position:absolute;left:84px;top:456px}} .s svg{{display:block}} .q{{position:absolute;left:{SEAM}px;top:337px;margin:0;font:400 36px/56px Inter;color:var(--color-text-secondary);white-space:nowrap}}</style>"
        f'<body class="slide"><main class="piece"><div class="c">{piece["claim"]}</div><p class="p">{build.lines(piece["proof"])}</p><p class="q">Sample: invented data, monad.example/garden</p><div class="s">{svg}</div></main></body></html>'
    )
