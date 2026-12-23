<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the two comparisons were made

Route C of `.ai-docs/reports/directions/2026-12-23-type-language/source/`, unchanged, rendered twice with its kit: once with Barlow 1.422, as signed, and once with 1.408. Only the eight files of Barlow differ. A small web server serves the pages, since a Chromium packaged as a snap cannot open a page in a hidden folder.

Needs `node`, Chromium, `curl`, `python3` and its Pillow. Run it from `armorer/`, with an empty folder outside the repository as `out`:

```bash
out="${1:?an empty folder}"
source="${PWD}/.ai-docs/reports/directions/2026-12-23-type-language/source"
raw=https://raw.githubusercontent.com
npm=https://registry.npmjs.org
declare -A barlow=(
  [1.422]=dc2940e2e04ef4ec96c07e23e0f02aefbddd343b
  [1.408]=b4726ddf91525818e85e5fce111c285b9273d764
)
for version in "${!barlow[@]}"; do
  at="${out}/${version}"
  mkdir -p "${at}/kit/fonts" "${at}/kit/apca" "${at}/node_modules/colorparsley"
  cp -r "${source}/kit" "${source}/C" "${at}/"
  sed -i 's#"file://" + resolve(pagePath)#process.env.BASE + pagePath#' "${at}/kit/tool.mjs"
  curl -fsS "${npm}/apca-w3/-/apca-w3-0.1.9.tgz" | tar -xz -C "${at}/kit/apca"
  curl -fsS "${npm}/colorparsley/-/colorparsley-0.1.8.tgz" |
    tar -xz -C "${at}/node_modules/colorparsley" --strip-components=1
  for style in Thin ExtraLight Light Regular Italic Medium SemiBold Bold; do
    printf 'url = "%s"\noutput = "%s"\n' \
      "${raw}/jpt/barlow/${barlow[${version}]}/fonts/woff2/Barlow-${style}.woff2" \
      "${at}/kit/fonts/Barlow-${style}.woff2"
  done | curl -fsS --parallel -K -
  curl -fsS -o "${at}/kit/fonts/InterVariable.ttf" \
    "${raw}/rsms/inter/v4.1/docs/font-files/InterVariable.ttf"
  curl -fsS -o "${at}/kit/fonts/Literata-VF.woff2" \
    "${raw}/googlefonts/literata/3.103/fonts/webfonts/Literata%5Bopsz,wght%5D.woff2"
  curl -fsS -o "${at}/kit/fonts/JetBrainsMono-VF.ttf" \
    "${raw}/JetBrains/JetBrainsMono/v2.304/fonts/variable/JetBrainsMono%5Bwght%5D.ttf"
done
python3 -I -m http.server 8791 --bind 127.0.0.1 --directory "${out}" 2>/dev/null &
server=$!
sleep 1
for version in "${!barlow[@]}"; do
  export BASE="http://127.0.0.1:8791/${version}/C/"
  tool="${out}/${version}/kit/tool.mjs"
  node "${tool}" shot evidence.html "${out}/${version}-390.png" --w 390 --h 844
  node "${tool}" shot evidence.html "${out}/${version}-1440.png" --w 1440 --h 900
done
kill "${server}"
python3 -I - "${out}" <<'PYTHON'
import sys
from PIL import Image

for width, crop in ((390, None), (1440, (240, 100, 1040, 560))):
    pair = [Image.open(f"{sys.argv[1]}/{version}-{width}.png").convert("RGB").crop(crop) for version in ("1.422", "1.408")]
    both = Image.new("RGB", (sum(image.width for image in pair) + 32, pair[0].height), "white")
    both.paste(pair[0], (0, 0))
    both.paste(pair[1], (pair[0].width + 32, 0))
    both.save(f"{sys.argv[1]}/evidence-{width}.png", optimize=True)
PYTHON
```
