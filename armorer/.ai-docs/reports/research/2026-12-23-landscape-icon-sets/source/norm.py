# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, re, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from names import S, C, M

J = os.environ["WORK"] + "/"


def norm(s, p):
    t = open(p, encoding="utf-8").read()
    t = re.sub(r"<\?xml.*?\?>|<!--.*?-->", "", t, flags=re.S).strip()
    t = (
        re.sub(r"var\(--iconPrimary, #222\)", "#000", t)
        .replace("currentColor", "#000")
        .replace("currentcolor", "#000")
    )
    m = re.match(r"<svg\b[^>]*>", t)
    tag = m.group(0)
    body = t[m.end() :]
    vb = re.search(r'viewBox="([^"]+)"', tag)
    if vb:
        vb = vb.group(1)
    else:
        vb = "0 0 %s %s" % (
            re.search(r'width="([\d.]+)', tag).group(1),
            re.search(r'height="([\d.]+)', tag).group(1),
        )
    keep = " ".join(
        a
        for a in re.findall(
            r'(?:fill|stroke|stroke-width|stroke-linecap|stroke-linejoin)="[^"]*"',
            tag,
        )
    )
    if s == "cloudscape":
        keep = 'fill="none" stroke="#000" stroke-width="2"'
        body = re.sub(
            r'class="([^"]*)"',
            lambda m: (
                (' fill="#000"' if "filled" in m.group(1) else "")
                + (' stroke="none"' if "no-stroke" in m.group(1) else "")
                + (
                    ' stroke-linejoin="round"'
                    if "linejoin-round" in m.group(1)
                    else ""
                )
            ),
            body,
        )
        body = re.sub(
            r'(<\w+[^>]*?) fill="none"([^>]*? fill="#000")', r"\1\2", body
        )
    return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s" %s>%s' % (
        vb,
        keep,
        body,
    )


if __name__ == "__main__":
    for s, f in S.items():
        d = J + "norm/" + s
        os.makedirs(d, exist_ok=True)
        for c, n in zip(C, M[s].split()):
            if n == "-":
                continue
            open(f"{d}/{c}.svg", "w").write(norm(s, f % n))
    print("ok")
