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

LESS = "the programs take a third less space"
REPAIR = "a bad block is repaired from the other copy"
JOIN = "a second disk of any kind joins with no reformat"
TWICE = f"the journal writes each block twice, and {REPAIR}"
REQUESTS = "a simulated HDD pays for each request, a real one for each seek"
NOISE = "a reading varies this much, and no setting of ours explains it"
PROCESSOR = "what a cipher and a checksum cost changes with the processor"
XEON = "three simulated HDDs cost more CPU on a Xeon, ours most: cause unknown"

LIMITS = [
    ("One NVMe", "programs written", 0.55, f"{LESS}, and {JOIN}"),
    ("One NVMe", "programs read", 0.55, JOIN),
    ("One NVMe", "large write", 0.65, JOIN),
    ("One NVMe", "large read", 0.8, JOIN),
    ("One NVMe", "write cpu", 0.6, JOIN),
    ("One NVMe", "read cpu", 0.8, JOIN),
    ("One NVMe", "random read", 0.55, JOIN),
    ("One NVMe", "random write", 0.75, JOIN),
    ("One NVMe", "latency", 0.7, JOIN),
    ("One NVMe", SYNCED, 0.65, JOIN),
    ("Two NVMe, the system", "programs written", 0.65, f"{LESS}, and {REPAIR}"),
    ("Two NVMe, the system", "programs read", 0.5, REPAIR),
    ("Two NVMe, the system", "large write", 0.6, REPAIR),
    ("Two NVMe, the system", "large read", 0.65, REPAIR),
    ("Two NVMe, the system", "write cpu", 0.55, REPAIR),
    ("Two NVMe, the system", "read cpu", 0.75, REPAIR),
    ("Two NVMe, the system", "random read", 0.55, REPAIR),
    ("Two NVMe, the system", "latency", 0.75, REPAIR),
    ("Two NVMe, the system", SYNCED, 0.55, REPAIR),
    ("Two NVMe, the fast data", "large read", 0.85, NOISE),
    ("Two NVMe, the fast data", "read cpu", 0.61, PROCESSOR),
    ("Two NVMe, the fast data", "random read", 0.8, NOISE),
    (
        "One NVMe and its partner, an HDD",
        "programs written",
        0.4,
        f"{LESS}, and {TWICE}",
    ),
    ("One NVMe and its partner, an HDD", "programs read", 0.6, REPAIR),
    ("One NVMe and its partner, an HDD", "large write", 0.25, TWICE),
    ("One NVMe and its partner, an HDD", "large read", 0.7, REPAIR),
    ("One NVMe and its partner, an HDD", "write cpu", 0.45, REPAIR),
    ("One NVMe and its partner, an HDD", "read cpu", 0.65, REPAIR),
    ("One NVMe and its partner, an HDD", "random read", 0.65, REPAIR),
    ("One NVMe and its partner, an HDD", "latency", 0.7, REPAIR),
    ("Three HDDs, the large data", "large write", 0.45, REQUESTS),
    ("Three HDDs, the large data", "write cpu", 0.7, XEON),
    ("Three HDDs, the large data", "read cpu", 0.61, PROCESSOR),
    ("Three HDDs, the large data", SYNCED, 0.85, NOISE),
]

OWN_LIMITS: dict[str, dict[tuple[str, str], float]] = {
    "25-1": {},
    "25-17": {},
    "6-173": {
        ("Two NVMe, the system", "programs written"): 0.5,
        ("Two NVMe, the system", SYNCED): 0.4,
    },
}
NEEDED_RUNS = 3

SMALLEST_GAINS = {
    "programs space": (1.25, "the programs are no longer compressed")
}
SPEED_GAINS = {
    ("Two NVMe, the fast data", "write cpu"): (
        1.05,
        "the fast data no longer take less CPU to write",
    )
}

PARTNER = "One NVMe and its partner, an HDD"
LARGE = "Three HDDs, the large data"
READ, WRITES, WAIT = (
    ALL_MEASURES[key][0] for key in ("large read", "random write", "latency")
)

JOINS = (
    "Ours adds md with one leg and dm-integrity, so that a second disk joins"
    " with no new format, and then repairs a damaged block."
)
REPAIRS = (
    "Ours adds dm-integrity under each copy, so that a damaged block is"
    " repaired from the other: md alone cannot tell which is right."
)
EQUAL = (
    "The guarantees are equal, in this table alone: a difference is what our"
    " settings gain or cost."
)
OUTLIVES = (
    "Ours adds a third copy of the metadata, which outlives two lost disks, and"
    " autodefrag, which keeps in few pieces a file rewritten in parts."
)
COMPARED = [
    ("One NVMe", JOINS),
    ("Two NVMe, the system", REPAIRS),
    ("Two NVMe, the fast data", EQUAL),
    (PARTNER, REPAIRS),
    (LARGE, OUTLIVES),
]

THE_DISK = "the limit of the simulated disk, not a speed"
ONE_REQUEST = (
    f"{WRITES}: plain NixOS waits for a request to the HDD at each block. Ours"
    " answers once the block is in the journal of dm-integrity, still in"
    " memory, and writes it later in large requests. A real HDD has a cache of"
    " its own, which likely narrows this."
)
ONE_HDD = (
    "One HDD: its large file read, and its 4 KiB rows but the synced writes,"
    f" are {THE_DISK}."
)
NOTES = [
    (PARTNER, ONE_REQUEST),
    (PARTNER, ONE_HDD),
    (LARGE, f"{READ}; {WRITES}; {WAIT}: {THE_DISK}."),
]
