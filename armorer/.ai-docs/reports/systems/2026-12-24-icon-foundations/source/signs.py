# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json, math, sys
from pathlib import Path

HALF = 0.75


def n(v):
    s = f"{v:.3f}".rstrip("0").rstrip(".")
    return "0" if s in ("-0", "") else s


def pt(p):
    return f"{n(p[0])} {n(p[1])}"


def unit(a, b):
    d = math.dist(a, b)
    return ((b[0] - a[0]) / d, (b[1] - a[1]) / d)


def bar(x, y, w, h):
    return f"M{n(x)} {n(y)}h{n(w)}v{n(h)}h{n(-w)}z"


def rounded(points, r):
    d = []
    for i, p in enumerate(points):
        a, b = points[i - 1], points[(i + 1) % len(points)]
        u, v = unit(p, a), unit(p, b)
        turn = math.acos(-(u[0] * v[0] + u[1] * v[1]))
        t = r * math.tan(turn / 2)
        s, e = (
            (p[0] + u[0] * t, p[1] + u[1] * t),
            (p[0] + v[0] * t, p[1] + v[1] * t),
        )
        d.append(f"{'L' if d else 'M'}{pt(s)}A{n(r)} {n(r)} 0 0 1 {pt(e)}")
    return "".join(d) + "z"


def octagon(r, low=1, high=15):
    k = (high - low) / (2 + math.sqrt(2))
    a, b = low + k, high - k
    return rounded(
        [
            (a, low),
            (b, low),
            (high, a),
            (high, b),
            (b, high),
            (a, high),
            (low, b),
            (low, a),
        ],
        r,
    )


def cross(reach):
    k = HALF * math.sqrt(2)
    c = reach
    pts = [
        (8, 8 - k),
        (8 + c - k / 2, 8 - c - k / 2),
        (8 + c + k / 2, 8 - c + k / 2),
        (8 + k, 8),
        (8 + c + k / 2, 8 + c - k / 2),
        (8 + c - k / 2, 8 + c + k / 2),
        (8, 8 + k),
        (8 - c + k / 2, 8 + c + k / 2),
        (8 - c - k / 2, 8 + c - k / 2),
        (8 - k, 8),
        (8 - c - k / 2, 8 - c + k / 2),
        (8 - c + k / 2, 8 - c - k / 2),
    ]
    return "M" + "L".join(pt(p) for p in pts) + "z"


def triangle(apex, base, half):
    line = [(8, apex), (8 + half, base), (8 - half, base)]
    out = []
    for i, p in enumerate(line):
        a, b = line[i - 1], line[(i + 1) % 3]
        u, v = unit(a, p), unit(p, b)
        s, e = (
            (p[0] + u[1] * HALF, p[1] - u[0] * HALF),
            (p[0] + v[1] * HALF, p[1] - v[0] * HALF),
        )
        out.append(f"{'L' if out else 'M'}{pt(s)}A.75 .75 0 0 1 {pt(e)}")
    tilt = math.atan2(half, base - apex)
    top = apex + HALF / math.sin(tilt)
    foot = base - HALF
    w = (foot - top) * math.tan(tilt)
    return "".join(out) + "z" + f"M8 {n(top)}L{n(8 - w)} {n(foot)}H{n(8 + w)}z"


def ring():
    return "M1 8a7 7 0 1 1 14 0a7 7 0 1 1 -14 0zM8 2.5a5.5 5.5 0 1 0 0 11a5.5 5.5 0 1 0 0 -11z"


def check(elbow, left, right, turn=(0.63, 0.7766)):
    dx, dy = turn
    a = (elbow[0] - dx * left, elbow[1] - dy * left)
    c = (elbow[0] + dx * right, elbow[1] - dy * right)
    u, v = (dx, dy), (dx, -dy)
    inner = (elbow[0], elbow[1] - HALF / dx)
    side = lambda p, q, s: (p[0] - q[1] * HALF * s, p[1] + q[0] * HALF * s)
    return f"M{pt(side(a, u, 1))}L{pt(side(elbow, u, 1))}A.75 .75 0 0 0 {pt(side(elbow, v, 1))}L{pt(side(c, v, 1))}L{pt(side(c, v, -1))}L{pt(inner)}L{pt(side(a, u, -1))}z"


def board(x, y, w, h):
    o, i = 2, 0.5

    def box(x, y, w, h, r, way):
        if way:
            return f"M{n(x)} {n(y + r)}a{n(r)} {n(r)} 0 0 1 {n(r)} {n(-r)}h{n(w - 2 * r)}a{n(r)} {n(r)} 0 0 1 {n(r)} {n(r)}v{n(h - 2 * r)}a{n(r)} {n(r)} 0 0 1 {n(-r)} {n(r)}h{n(2 * r - w)}a{n(r)} {n(r)} 0 0 1 {n(-r)} {n(-r)}z"
        return f"M{n(x + r)} {n(y)}a{n(r)} {n(r)} 0 0 0 {n(-r)} {n(r)}v{n(h - 2 * r)}a{n(r)} {n(r)} 0 0 0 {n(r)} {n(r)}h{n(w - 2 * r)}a{n(r)} {n(r)} 0 0 0 {n(r)} {n(-r)}v{n(2 * r - h)}a{n(r)} {n(r)} 0 0 0 {n(-r)} {n(-r)}z"

    return box(x, y, w, h, o, True) + box(
        x + 1.5, y + 1.5, w - 3, h - 3, i, False
    )


def path(d):
    return f'<path fill="currentcolor" fill-rule="evenodd" d="{d}" clip-rule="evenodd"/>'


bang = bar(7.25, 6.25, 1.5, 3.25) + bar(7.25, 10.5, 1.5, 1.5)
eye = bar(7.25, 4.875, 1.5, 1.5) + bar(7.25, 7.375, 1.5, 3.75)
warn = triangle(1.9, 13.75, 6.35) + bang
info = board(1, 2.5, 14, 11) + eye
route = {
    "error": path(octagon(0.5) + cross(2.67)),
    "warning": path(warn),
    "success": '<circle stroke="currentColor" stroke-width="1.5" cx="8" cy="8" r="6.25"/><path stroke="currentColor" stroke-width="1.5" d="M5.1 8.2l2 2 3.8-4.2"/>',
    "info": path(info),
}
drawn = lambda name: (
    f'<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="none" viewBox="0 0 16 16">{versions["5 signed"][name]}</svg>\n'
)
versions = {
    "0 route A, as chosen": route,
    "1 corners of the set, .75": route
    | {"error": path(octagon(0.75) + cross(2.67))},
    "2 the check of the set": route
    | {
        "error": path(octagon(0.75) + cross(2.67)),
        "success": path(ring() + check((7.05, 10.3), 2.55, 5.1)),
    },
    "3 the check, larger": route
    | {
        "error": path(octagon(0.75) + cross(2.67)),
        "success": path(ring() + check((7.0, 10.55), 2.8, 5.7)),
    },
    "4 cross as long as the check": route
    | {
        "error": path(octagon(0.75) + cross(2.9)),
        "success": path(ring() + check((7.05, 10.3), 2.55, 5.1)),
    },
    "5 signed": route
    | {
        "error": path(octagon(0.75) + cross(2.9)),
        "success": path(ring() + check((7.0, 10.55), 2.8, 5.7)),
    },
}
if __name__ == "__main__":
    out = Path(sys.argv[1])
    (out / "versions.json").write_text(json.dumps(versions, indent=1))
    for name in route:
        head = "<!--\nSPDX-FileCopyrightText: 2026 Andrea Zorzi\n\nSPDX-License-Identifier: AGPL-3.0-or-later\n-->\n"
        (out / f"{name}.svg").write_text(head + drawn(name))
