# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import math
import sys


def to_lin(L, C, H):
    a = C * math.cos(math.radians(H))
    b = C * math.sin(math.radians(H))
    l_ = L + 0.3963377774 * a + 0.2158037573 * b
    m_ = L - 0.1055613458 * a - 0.0638541728 * b
    s_ = L - 0.0894841775 * a - 1.2914855480 * b
    l, m, s = l_**3, m_**3, s_**3
    return (
        4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
        -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
        -0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s,
    )


def in_gamut(L, C, H):
    return all(-1e-9 <= c <= 1 + 1e-9 for c in to_lin(L, C, H))


def cmax(L, H):
    lo, hi = 0.0, 0.5
    for _ in range(60):
        mid = (lo + hi) / 2
        if in_gamut(L, mid, H):
            lo = mid
        else:
            hi = mid
    return lo


def enc(c):
    c = min(max(c, 0.0), 1.0)
    return 12.92 * c if c <= 0.0031308 else 1.055 * c ** (1 / 2.4) - 0.055


def hexof(L, C, H):
    return "#" + "".join(f"{round(enc(c) * 255):02X}" for c in to_lin(L, C, H))


if __name__ == "__main__":
    for arg in sys.argv[1:]:
        L, C, H = (float(x) for x in arg.split(","))
        m = cmax(L, H)
        print(
            json.dumps(
                {
                    "oklch": [L, C, H],
                    "hex": hexof(L, C, H),
                    "in_srgb": in_gamut(L, C, H),
                    "cmax_srgb": round(m, 4),
                    "share": round(C / m, 3) if m else None,
                }
            )
        )
