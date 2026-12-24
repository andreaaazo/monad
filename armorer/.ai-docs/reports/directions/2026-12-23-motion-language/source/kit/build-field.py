# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Turns the still artwork into a field of lines that can gather.

python3 build.py <artwork.png> <output folder>
"""

import json
import pathlib
import sys

import numpy as np
from PIL import Image
from scipy.ndimage import (
    distance_transform_edt,
    gaussian_filter,
    gaussian_filter1d,
    median_filter,
    percentile_filter,
    minimum_filter1d,
)

picture_path, out = map(pathlib.Path, sys.argv[1:])
out.mkdir(parents=True, exist_ok=True)
picture = np.asarray(Image.open(picture_path).convert("RGB"), dtype=float) / 255
value = picture.max(axis=2)
H, W = value.shape


def peaks(x):
    c = value[:, max(0, x - 1) : x + 2].mean(axis=1)
    found = []
    for y in range(2, H - 2):
        if (
            c[y] >= c[y - 1]
            and c[y] > c[y + 1]
            and c[y] - c[max(0, y - 6) : y + 7].min() > 0.035
        ):
            a, b, d = c[y - 1 : y + 2]
            k = a - 2 * b + d
            found.append(y + (0.5 * (a - d) / k if k else 0))
    return np.array(found)


P = [peaks(x) for x in range(W)]


def follow(x0, y0, step, x1, stop=8):
    y, slope, path, missed, x = y0, 0.0, {x0: y0}, 0, x0
    while x != x1:
        x += step
        guess = y + slope * step
        q = P[x]
        k = np.abs(q - guess).argmin()
        if abs(q[k] - guess) < 2.2:
            slope = 0.85 * slope + 0.15 * (q[k] - y) * step
            y, missed, path[x] = q[k], 0, q[k]
        else:
            missed, y = missed + 1, guess
        if missed > stop:
            break
    return path


def track(path, xa, xb):
    points = np.array(sorted(path.items()))
    return np.interp(np.arange(xa, xb + 1), points[:, 0], points[:, 1])


def hermite(x, x0, y0, m0, x1, y1, m1):
    h = x1 - x0
    t = (x - x0) / h
    return (
        (2 * t**3 - 3 * t**2 + 1) * y0
        + (t**3 - 2 * t**2 + t) * h * m0
        + (-2 * t**3 + 3 * t**2) * y1
        + (t**3 - t**2) * h * m1
    )


L = [y for y in P[450] if y > 300]
M = [y for i, y in enumerate([y for y in P[950] if y > 300]) if i != 50]
R = [y for y in P[1600] if y > 300]


def flat_a():
    X = np.arange(450, 951)
    top, low = (track(follow(450, L[i], 1, 950), 450, 950) for i in (10, 38))
    rows = [top]
    for i in range(11, 38):
        a, b = L[i], M[i + 16]
        xl = int(np.clip(703 - (a - 550) * 0.46, 462, 703))
        xr = int(np.clip(807 + (b - 560) * 0.3, 807, 938))
        left = (track(follow(450, a, 1, xl), 450, 950) - top) / (low - top)
        right = (track(follow(950, b, -1, xr), 450, 950) - top) / (low - top)
        u, v = xl - 450, xr - 450
        ml = (left[u] - left[u - 40]) / 40 if u > 70 else 0
        mr = (right[v + 40] - right[v]) / 40 if v < 430 else 0
        f = np.where(
            X <= xl,
            left,
            np.where(
                X >= xr, right, hermite(X, xl, left[u], ml, xr, right[v], mr)
            ),
        )
        rows.append(top + gaussian_filter1d(f, 3, mode="nearest") * (low - top))
    return np.sort(np.array(rows + [low]), axis=0)


def align(F, Q, d, skip=26):
    n, m = len(F), len(Q)
    C, B = np.full((n + 1, m + 1), 1e9), np.zeros((n + 1, m + 1), int)
    C[0, 0] = 0
    for i in range(n + 1):
        for j in range(m + 1):
            if i and C[i - 1, j] + skip < C[i, j]:
                C[i, j], B[i, j] = C[i - 1, j] + skip, 1
            if j and C[i, j - 1] + skip < C[i, j]:
                C[i, j], B[i, j] = C[i, j - 1] + skip, 2
            if i and j:
                o = Q[j - 1] - F[i - 1]
                c = C[i - 1, j - 1] + min(
                    20, 0.8 * min(abs(o - d[i - 1]), abs(o) + 8)
                )
                if c < C[i, j]:
                    C[i, j], B[i, j] = c, 3
    i, j, res = n, m, np.full(n, np.nan)
    while i or j:
        b = B[i, j]
        if b == 3:
            res[i - 1] = Q[j - 1]
        i, j = i - (b != 2), j - (b != 1)
    return res


def letter_a():
    F = flat_a()
    n, w = F.shape
    G, d = np.full((n, w), np.nan), np.zeros(n)
    for k in range(w - 1, -1, -1):
        q = P[450 + k]
        q = q[
            (q > 1.5 * F[0, k] - 0.5 * F[1, k])
            & (q < 1.5 * F[-1, k] - 0.5 * F[-2, k])
        ]
        G[:, k] = align(F[:, k], q, d)
        lift = G[:, k] - F[:, k]
        d = np.where(np.isnan(lift), d, lift)
    for i in range(n):
        ok = ~np.isnan(G[i])
        G[i] = np.interp(np.arange(w), np.nonzero(ok)[0], G[i][ok])
    D = median_filter(np.sort(G, axis=0) - F, size=(1, 7), mode="nearest")
    D = gaussian_filter1d(D, 1.2, axis=1, mode="nearest")
    D[0], D[-1] = 0, 0
    return F, D, np.zeros_like(F)


BAR = [
    (1006, 526, 533, 542, 555, 588), (1010, 524, 531, 540, 553, 586), (1040, 514, 521, 529, 544, 577),
    (1070, 503, 510, 518, 534, 569), (1100, 494, 501, 508, 525, 562), (1130, 486, 491, 497, 517, 555),
    (1160, 479, 485, 492, 510, 549), (1190, 474, 479, 485, 505, 544), (1220, 469, 474, 481, 500, 540),
    (1250, 464, 469, 478, 497, 536), (1280, 459, 465, 475, 494, 532), (1310, 455, 462, 473, 491, 528),
    (1340, 450, 458, 471, 489, 524), (1370, 448, 455, 467, 484, 518), (1400, 446, 453, 463, 479, 511),
    (1430, 443, 450, 458, 474, 505),
]  # fmt: skip
ARC = [
    (1190, 666, 684, 704, 725, 746), (1205, 661, 674, 690, 716, 743), (1220, 650, 657, 675, 705, 736),
    (1250, 642, 648, 663, 685, 721), (1280, 639, 645, 658, 679, 711), (1305, 641, 650, 662, 676, 706),
]  # fmt: skip
FOOT = [
    (1022, 899, 906, 914, 922, 926, 955), (1040, 888, 892, 897, 901, 909, 939), (1070, 878, 882, 886, 891, 900, 929),
    (1100, 860, 864, 867, 871, 893, 921), (1130, 849, 855, 861, 865, 887, 914), (1160, 844, 849, 854, 861, 882, 909),
    (1190, 840, 845, 849, 857, 878, 904), (1220, 838, 841, 844, 855, 876, 901), (1250, 834, 837, 840, 853, 874, 899),
    (1280, 828, 832, 835, 851, 872, 897), (1310, 822, 827, 831, 849, 870, 895), (1340, 814, 820, 826, 845, 868, 892),
    (1370, 804, 811, 817, 840, 863, 887), (1400, 792, 800, 808, 833, 856, 880), (1430, 777, 787, 796, 821, 845, 871),
    (1460, 760, 771, 782, 805, 832, 857), (1490, 743, 752, 762, 787, 813, 842), (1520, 733, 742, 752, 768, 791, 820),
]  # fmt: skip


def letter_z():
    X = np.arange(950, 1601)
    n = 36
    F = np.zeros((n, len(X)))
    whole = {
        j: track(follow(950, M[j], 1, 1600), 950, 1600)
        for j in (24, 34, 35, 36, 37, 38, 44, 45, 46)
    }
    end = max(follow(950, M[24], 1, 1600))
    k = end - 950 - 6
    whole[24][k:] = whole[24][k] + (
        whole[24][k] - whole[24][k - 60]
    ) / 60 * np.arange(len(X) - k)
    low = track(follow(950, M[55], 1, 1600), 950, 1600)
    high = track(follow(1600, R[25], -1, 950), 950, 1600)
    a, b = 110, 560
    whole[55] = np.where(
        X <= 950 + a,
        low,
        np.where(
            X >= 950 + b,
            high,
            hermite(
                X,
                950 + a,
                low[a],
                (low[a] - low[a - 40]) / 40,
                950 + b,
                high[b],
                (high[min(650, b + 40)] - high[b]) / 40,
            ),
        ),
    )
    rows = {j: v for j, v in whole.items()}
    at = lambda x, y: P[x][np.abs(P[x] - y).argmin()]

    def fill(js, top, bottom, xl, yl, xr, yr):
        for j, l, r in zip(js, yl, yr):
            fl = (at(xl, l) - rows[top][xl - 950]) / (
                rows[bottom][xl - 950] - rows[top][xl - 950]
            )
            fr = (at(xr, r) - rows[top][xr - 950]) / (
                rows[bottom][xr - 950] - rows[top][xr - 950]
            )
            f = fl + (fr - fl) * np.clip((X - xl) / (xr - xl), 0, 1)
            rows[j] = rows[top] + f * (rows[bottom] - rows[top])

    fill(range(25, 34), 24, 34, 980, (524, 531, 538, 547, 556, 566, 578, 590, 603), 1490, (427, 439, 450, 462, 474, 486, 497, 509, 521))  # fmt: skip
    fill(range(39, 44), 38, 44, 1160, (670, 690, 710, 730, 751), 1370, (631, 649, 667, 686, 705))  # fmt: skip
    fill(range(47, 55), 46, 55, 980, (892, 915, 936, 956, 975, 992, 1008, 1024), 1580, (705, 722, 739, 756, 773, 791, 810, 828))  # fmt: skip
    J = list(range(24, 56))
    F = np.sort(np.array([rows[j] for j in J]), axis=0)
    D = np.zeros_like(F)

    def lift(js, table, x0, x1):
        t = np.array(table, dtype=float)
        for c, j in enumerate(js):
            i = J.index(j)
            final = np.interp(X, t[:, 0], t[:, c + 1])
            final = gaussian_filter1d(final, 5, mode="nearest")
            inside = (X >= x0) & (X <= x1)
            D[i, inside] = (final - F[i])[inside]

    lift(range(29, 34), BAR, 1003, 1436)
    lift(range(39, 44), ARC, 1190, 1312)
    lift(range(48, 54), FOOT, 1022, 1532)
    D = gaussian_filter1d(D, 1.6, axis=1, mode="nearest")
    for j in range(39, 44):
        D[J.index(j)] = gaussian_filter1d(D[J.index(j)], 4, mode="nearest")
    hidden = np.zeros_like(F)
    for js, x0, x1 in (
        (range(25, 35), 1000, 1478),
        (range(38, 45), 1180, 1345),
        ((46,), 1300, 1562),
        (range(47, 56), 1010, 1562),
    ):
        for j in js:
            hidden[J.index(j), (X >= x0) & (X <= x1)] = 1
    return F, D, hidden


def width(column, y):
    """The width of a line at half of its light, as 2 sigma squared."""
    near = range(max(0, y - 2), min(H, y + 3))
    peak = max(near, key=lambda at: column[at])
    half = (column[peak] + column[max(0, peak - 12) : peak + 13].min()) / 2
    up = next((d for d in range(1, 9) if column[max(0, peak - d)] < half), 9)
    down = next(
        (d for d in range(1, 9) if column[min(H - 1, peak + d)] < half), 9
    )
    return min(max((min(up, down) * 2 - 1) ** 2 / 2.77, 2.4), 9)


ground_value = np.stack(
    [percentile_filter(picture[..., c], 22, size=(91, 3)) for c in range(3)],
    axis=2,
)
beside = ground_value[640:940, 1597:1598].copy()
ground_value[640:940, 1200:1610] = minimum_filter1d(
    minimum_filter1d(ground_value, 121, axis=0), 181, axis=1
)[640:940, 1200:1610]
across = np.linspace(0, 1, 230)[None, :, None]
ground_value[640:940, 1380:1610] = (
    ground_value[640:940, 1380:1381] * (1 - across)
    + gaussian_filter1d(beside, 8, axis=0) * across
)
ground_value = np.stack(
    [gaussian_filter(ground_value[..., c], (14, 10)) for c in range(3)], axis=2
)
sheets = []
ground = picture.copy()
for x0, (F, D, hidden) in ((450, letter_a()), (950, letter_z())):
    n, w = F.shape
    G = F + D
    F = gaussian_filter1d(F, 14, axis=1, mode="nearest")
    D = G - F
    alpha = np.zeros((n, w))
    edge = np.minimum(
        np.arange(w) / 8, (w - 1 - np.arange(w)) / (8 if x0 == 450 else 32)
    )
    calmed = np.ones((n, w), dtype=bool)
    for i in range(n):
        moves = (np.abs(D[i]) > 0.6) | (hidden[i] > 0)
        if moves.any():
            far = distance_transform_edt(~moves)
            calmed[i] = far > 4
            near = np.clip(1 - far / 64, 0, 1)
            alpha[i] = near * near * (3 - 2 * near) * np.clip(edge, 0, 1)
    light = np.zeros((n, w, 3))
    wide = np.zeros((n, w))
    for i in range(n):
        for k in range(w):
            y = int(round(G[i, k]))
            strip = picture[max(0, y - 2) : y + 3, x0 + k]
            light[i, k] = strip[strip.max(axis=1).argmax()]
            wide[i, k] = width(picture[:, x0 + k].max(axis=1), y)
    light = np.clip(gaussian_filter1d(light, 3, axis=1, mode="nearest"), 0, 1)
    wide = gaussian_filter1d(
        median_filter(wide, size=(1, 9), mode="nearest"),
        3,
        axis=1,
        mode="nearest",
    )
    quiet = np.zeros_like(light)
    calm = np.zeros((n, w))
    for i in range(n):
        still = calmed[i]
        calm[i] = (
            np.interp(np.arange(w), np.nonzero(still)[0], wide[i, still])
            if still.any()
            else np.median(wide[i])
        )
        for c in range(3):
            if still.any():
                quiet[i, :, c] = np.interp(
                    np.arange(w), np.nonzero(still)[0], light[i, still, c]
                )
            else:
                quiet[i, :, c] = np.median(light[i, :, c])
    quiet = gaussian_filter1d(quiet, 20, axis=1, mode="nearest")
    quiet *= np.minimum(
        1, 0.96 / np.maximum(quiet.max(axis=2, keepdims=True), 1e-6)
    )
    for k in range(w):
        order = np.argsort(G[:, k])
        a = np.interp(
            np.arange(H),
            G[order, k],
            np.clip(2 * alpha[order, k] - 1, 0, 1),
            left=0,
            right=0,
        )
        a = gaussian_filter1d(a, 1.5)[:, None]
        ground[:, x0 + k] = (
            picture[:, x0 + k] * (1 - a) + ground_value[:, x0 + k] * a
        )
    for i in range(n):
        if alpha[i].max() < 0.05:
            continue
        keep = np.arange(0, w, 2)
        sheets.append(
            {
                "x": x0,
                "step": 2,
                "from": F[i, keep].round(2).tolist(),
                "to": G[i, keep].round(2).tolist(),
                "alpha": np.clip(2 * alpha[i, keep], 0, 1).round(3).tolist(),
                "wide": np.stack([calm[i, keep], wide[i, keep]], axis=1)
                .round(2)
                .tolist(),
                "quiet": (quiet[i, keep] * 255).round().astype(int).tolist(),
                "lit": (light[i, keep] * 255).round().astype(int).tolist(),
            }
        )
Image.fromarray((ground.clip(0, 1) * 255).round().astype("uint8")).save(
    out / "field-ground.png"
)
(out / "field-lines.json").write_text(
    json.dumps(
        {"width": W, "height": H, "lines": sheets}, separators=(",", ":")
    )
)
print(len(sheets), "lines that move")
