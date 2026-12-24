# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys
from PIL import Image
import numpy as np

for f in sys.argv[1:]:
    a = np.asarray(Image.open(f).convert("RGB")).astype(int)
    r, g, b = a[..., 0], a[..., 1], a[..., 2]

    def n(m):
        return int(m.sum())

    violet = n((abs(r - 172) < 14) & (abs(g - 133) < 14) & (abs(b - 255) < 14))
    sat = (b - g > 70) & (b > 200)
    from collections import Counter

    c = Counter(map(tuple, a[sat].tolist())).most_common(3)
    print(
        f"{f}: violet {violet}, saturated blue-violet {n(sat)}, commonest {c}"
    )
