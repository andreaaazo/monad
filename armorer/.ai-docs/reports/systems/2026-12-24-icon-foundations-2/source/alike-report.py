# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json

for name in ("signs", "all"):
    pairs = json.load(open(f"out/alike-{name}.json"))
    over = [p for p in pairs if p[1][0] > 0.75]
    print(
        f"{name}: {len(pairs)} pairs, {len(over)} over 0.75, at 16, 18 and 20 px, drawn by Chromium"
    )
    for pair, (likeness, size) in pairs[:6]:
        print(f"  {pair} {likeness:.2f} at {size}")
