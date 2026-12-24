# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

import judge

jobs = json.loads(Path(sys.argv[1]).read_text())
missed = 0
for job in jobs:
    got = json.loads((Path(sys.argv[2]) / f"{job['name']}.json").read_text())
    hits = [x for x in judge.judge(got) if job["expect"] in x.split(":")[0]]
    missed += not hits
    print(
        f"{'caught' if hits else 'MISSED'} {job['name']}: {hits[0] if hits else judge.judge(got)[:2]}"
    )
print(f"{len(jobs) - missed} caught of {len(jobs)}")
sys.exit(bool(missed))
