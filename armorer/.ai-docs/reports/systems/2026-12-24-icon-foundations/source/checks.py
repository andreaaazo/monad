# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import glob, json

combos = [json.load(open(f)) for f in glob.glob("out/combo-*.json")]
print(
    f"{len(combos)} combinations of theme, system, context and medium: {sum(len(d['apart']) for d in combos)} icons with an ink that is not their word's, {sum(not d['hidden'] for d in combos)} pages with an icon not hidden from assistive technology"
)
for f in sorted(glob.glob("out/wide-*.json")):
    d = json.load(open(f))
    print(
        f"{f[9:-5]}: {d['sideways']} px sideways, {d['small']} controls under 44 px, alone: {', '.join(x for x in d['lone'] if not x.startswith('null')) or 'none'}"
    )
for f in sorted(glob.glob("out/forced-*.json")):
    d = json.load(open(f))
    print(
        f[4:-5],
        "active" if d["active"] else "NOT ACTIVE",
        "; ".join(d["icons"]),
    )
