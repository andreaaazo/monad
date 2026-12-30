# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import Literal

import measures

SYNCED = "synced write"
ALL_MEASURES: dict[str, tuple[str, str, Literal["less", "more"]]] = {
    **measures.MEASURES,
    SYNCED: ("4 KiB writes, each synced", "per second", "more"),
}

HALF = "the programs take about half the space"
REPAIR = "a bad block is repaired from the other copy"
JOIN = "a second disk of any kind joins with no reformat"
TWICE = f"the journal writes each block twice, and {REPAIR}"
REQUESTS = "a simulated HDD pays for each request, a real one for each seek"
CHECKSUMS = "longer checksums are read once: with time the loss goes"
NOISE = "a reading varies this much, and no setting of ours explains it"
PROCESSOR = "what a cipher and a checksum cost changes with the processor"
XEON = "three simulated HDDs cost more CPU on a Xeon, ours most: cause unknown"

LIMITS = [
    ("One NVMe", "programs written", 0.45, f"{HALF}, and {JOIN}"),
    ("One NVMe", "programs read", 0.45, JOIN),
    ("One NVMe", "large write", 0.25, JOIN),
    ("One NVMe", "large read", 0.7, JOIN),
    ("One NVMe", "write cpu", 0.3, JOIN),
    ("One NVMe", "read cpu", 0.75, JOIN),
    ("One NVMe", "random read", 0.75, JOIN),
    ("One NVMe", "random write", 0.75, JOIN),
    ("One NVMe", "latency", 0.4, JOIN),
    ("One NVMe", SYNCED, 0.75, JOIN),
    ("Two NVMe, the system", "programs written", 0.65, f"{HALF}, and {REPAIR}"),
    ("Two NVMe, the system", "programs read", 0.5, REPAIR),
    ("Two NVMe, the system", "large write", 0.5, REPAIR),
    ("Two NVMe, the system", "large read", 0.65, REPAIR),
    ("Two NVMe, the system", "write cpu", 0.55, REPAIR),
    ("Two NVMe, the system", "read cpu", 0.75, REPAIR),
    ("Two NVMe, the system", "random read", 0.8, REPAIR),
    ("Two NVMe, the system", "latency", 0.4, REPAIR),
    ("Two NVMe, the system", SYNCED, 0.5, REPAIR),
    ("Two NVMe, the fast data", "large read", 0.25, NOISE),
    ("Two NVMe, the fast data", "read cpu", 0.61, PROCESSOR),
    (
        "One NVMe and its partner, an HDD",
        "programs written",
        0.4,
        f"{HALF}, and {TWICE}",
    ),
    ("One NVMe and its partner, an HDD", "programs read", 0.55, REPAIR),
    ("One NVMe and its partner, an HDD", "large write", 0.25, TWICE),
    ("One NVMe and its partner, an HDD", "large read", 0.7, REPAIR),
    ("One NVMe and its partner, an HDD", "write cpu", 0.45, REPAIR),
    ("One NVMe and its partner, an HDD", "read cpu", 0.45, REPAIR),
    ("One NVMe and its partner, an HDD", "random read", 0.55, REPAIR),
    ("One NVMe and its partner, an HDD", "latency", 0.35, REPAIR),
    ("Three HDDs, the large data", "large write", 0.25, REQUESTS),
    ("Three HDDs, the large data", "write cpu", 0.61, XEON),
    ("Three HDDs, the large data", "read cpu", 0.61, PROCESSOR),
    ("Three HDDs, the large data", "random read", 0.55, CHECKSUMS),
]

MILAN = "25-1"
GENOA = "25-17"
TURIN = "26-2"
GRANITE_RAPIDS = "6-173"
EMERALD_RAPIDS = "6-207"
ICE_LAKE = "6-106"
OWN_LIMITS: dict[str, dict[tuple[str, str], float]] = {
    MILAN: {},
    GENOA: {},
    TURIN: {},
    GRANITE_RAPIDS: {
        ("One NVMe", "read cpu"): 0.6,
        ("Two NVMe, the system", "programs written"): 0.5,
        ("Two NVMe, the system", "read cpu"): 0.5,
        ("Two NVMe, the system", SYNCED): 0.35,
    },
    EMERALD_RAPIDS: {
        ("One NVMe", SYNCED): 0.6,
        ("Two NVMe, the system", SYNCED): 0.25,
    },
    ICE_LAKE: {
        ("One NVMe", SYNCED): 0.65,
        ("Two NVMe, the system", "programs written"): 0.5,
        ("Two NVMe, the system", "read cpu"): 0.65,
        ("Two NVMe, the system", "random read"): 0.65,
        ("Two NVMe, the system", SYNCED): 0.25,
    },
}
NEEDED_RUNS = 3

SMALLEST_GAINS = {
    "programs space": (1.25, "the programs are no longer compressed")
}
