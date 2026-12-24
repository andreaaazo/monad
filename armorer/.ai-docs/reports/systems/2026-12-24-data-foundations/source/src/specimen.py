# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import math
import pathlib

HERE = pathlib.Path(__file__).parent
HUES = {
    "Signal Violet": 298.81,
    "Flux Blue": 273.81,
    "Resonance Ember": 58.81,
    "The red of an error": 27.0,
}
COLOURS = {
    "Signal Violet": (0.709587963, 0.176901996, 298.81),
    "Resonance Ember": None,
    "Flux Blue": (0.619587963, 0.072021312, 273.81),
}


def linear(light, chroma, hue):
    a, b = (
        chroma * math.cos(math.radians(hue)),
        chroma * math.sin(math.radians(hue)),
    )
    x = (light + 0.3963377774 * a + 0.2158037573 * b) ** 3
    y = (light - 0.1055613458 * a - 0.0638541728 * b) ** 3
    z = (light - 0.0894841775 * a - 1.2914855480 * b) ** 3
    return (
        4.0767416621 * x - 3.3077115913 * y + 0.2309699292 * z,
        -1.2684380046 * x + 2.6097574011 * y - 0.3413193965 * z,
        -0.0041960863 * x - 0.7034186147 * y + 1.7076147010 * z,
    )


def widest(light, hue):
    low, high = 0.0, 0.5
    for _ in range(50):
        half = (low + high) / 2
        if all(-1e-6 <= v <= 1 + 1e-6 for v in linear(light, half, hue)):
            low = half
        else:
            high = half
    return low


steps = [round(0.05 * i, 2) for i in range(1, 20)]
print(
    {k: round(100 * c[1] / widest(c[0], c[2])) for k, c in COLOURS.items() if c}
)
out = {
    "share": {
        "measure": "Share of the largest chroma that sRGB shows",
        "unit": "%",
        "one": "one value",
        "groups": [
            {"name": "Signal Violet", "code": False, "runs": [100]},
            {"name": "Resonance Ember", "code": False, "runs": [60]},
            {"name": "Flux Blue", "code": False, "runs": [35]},
        ],
        "rule": {"percent": 10},
        "digits": 0,
    },
    "chroma": {
        "digits": 3,
        "lanes": [
            {
                "full": f"lightness {x:.2f}",
                "mark": f"{x:.1f}" if x in (0.1, 0.3, 0.5, 0.7, 0.9) else "",
            }
            for x in steps
        ],
        "series": [
            {"name": n, "runs": [round(widest(x, h), 4) for x in steps]}
            for n, h in HUES.items()
        ],
        "unit": "chroma",
    },
}
(HERE / "specimen.json").write_text(json.dumps(out, indent=1) + "\n")
print([max(s["runs"]) for s in out["chroma"]["series"]])
