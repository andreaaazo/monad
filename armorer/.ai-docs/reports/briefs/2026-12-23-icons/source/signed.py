# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, re, shutil, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from candidates import atlassian, size

route, out = sys.argv[1], sys.argv[2]
os.makedirs(out + "/C", exist_ok=True)
os.makedirs(out + "/kit", exist_ok=True)
shutil.copy(route + "/kit/colour.css", out + "/kit/colour.css")
shutil.copy(route + "/C/route.css", out + "/C/route.css")
faces = [
    ("Inter", "100 900", "Inter"),
    ("JetBrains Mono", "100 800", "JetBrainsMono"),
    ("Literata", "200 900", "Literata"),
    ("Barlow", "400", "Barlow-Regular"),
    ("Barlow", "500", "Barlow-Medium"),
    ("Barlow", "600", "Barlow-SemiBold"),
]
open(out + "/kit/fonts.css", "w").write(
    "".join(
        f'@font-face{{font-family:"{f}";font-weight:{w};src:url("../fonts/{n}.ttf")}}'
        for f, w, n in faces
    )
)


def with_icon(page, words, name, after=False):
    icon = size(atlassian(name), 18).replace(
        "<svg ",
        '<svg style="display:inline-block;vertical-align:-.17em;margin-inline:'
        + (".4em 0" if after else "0 .45em")
        + '" ',
        1,
    )
    assert page.count(words) == 1, words
    return page.replace(words, words + icon if after else icon + words)


product = open(route + "/C/product.html").read()
evidence = open(route + "/C/evidence.html").read()
sign = re.compile(r'(<div class="state">)<svg.*?</svg>', re.S)
assert len(sign.findall(product)) == 1
icons = with_icon(product, "Try again", "retry")
icons = with_icon(icons, "Copy the result", "copy")
link = with_icon(
    evidence, "Read the script of the benchmark", "link-external", True
)
for name, page in {
    "product-none": sign.sub(r"\1", product),
    "product-signed": product,
    "product-icons": icons,
    "evidence-signed": evidence,
    "evidence-icons": link,
}.items():
    open(f"{out}/C/{name}.html", "w").write(page)
