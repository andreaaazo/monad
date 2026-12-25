# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Draw the sample: 240 faults by a fixed seed, shared among the packages by their count, 16 each at least."""

import collections, json, random, sys

faults = [json.loads(line) for line in open(sys.argv[1])]
groups = collections.defaultdict(list)
for fault in faults:
    groups[fault["file"].rsplit("/", 1)[0]].append(fault)
source = random.Random(20261225)
drawn = []
for name in sorted(groups):
    count = min(
        len(groups[name]), max(16, round(240 * len(groups[name]) / len(faults)))
    )
    drawn += source.sample(groups[name], count)
source.shuffle(drawn)
for index, fault in enumerate(drawn, 1):
    print(json.dumps({"id": f"K{index:03}", **fault}))
