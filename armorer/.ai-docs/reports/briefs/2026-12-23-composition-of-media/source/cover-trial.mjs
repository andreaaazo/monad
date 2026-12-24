// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// The trial of the cover: it checks the room, and is not a design. Its data are invented.
// Run: node cover-trial.mjs <package.json beside playwright-core> <Barlow-Medium.ttf, 1.408> <Chromium> <cover.png>
// Then: convert cover.png -resize 390x small.png
//       montage cover.png small.png -geometry +10+10 -tile 1x -background '#777' -strip cover-trial.png
// Inter is taken from the machine.
import fs from "node:fs";
import { createRequire } from "node:module";

const [pkg, barlow, chrome, out] = process.argv.slice(2);
const { chromium } = createRequire(pkg)("playwright-core");

const size = 56;
const line = 70;
const claim = (line + 0.727 * size) / 0.7; // ADR 0032, for two lines
// the base line of the second line: Inter's ascent is 0.96875, its content area 1.21
const base = 48 + (line - 1.21 * size) / 2 + 0.96875 * size + line;

const html = `<style>
@font-face { font-family: Claim; src: url(data:font/ttf;base64,${fs.readFileSync(barlow).toString("base64")}); }
* { margin: 0; box-sizing: border-box; }
#cover { position: relative; width: 1200px; height: 630px; overflow: hidden; background: #030306; color: #ececf0; font: 500 ${size}px/${line}px Inter; }
#cover > * { position: absolute; white-space: nowrap; }
#claim { left: 56px; font: 500 ${claim}px/1 Claim; color: #d9d8e2; }
#node { left: 361px; top: 123px; width: 56px; height: 56px; border-radius: 50%; background: #b184ff; border: 6px solid #ececf0; }
.bar { left: 266px; height: 40px; }
</style>
<div id="cover">
<div id="claim">38%<i style="display:inline-block"></i></div>
<div id="node"></div>
<div style="left:423px;top:48px">less water than a timer:<br>24 beds, 60 days, 1 garden</div>
<div style="left:56px;top:238px">Timer</div><div class="bar" style="top:253px;width:878px;background:#8a89a3"></div>
<div style="left:56px;top:322px">Soil</div><div class="bar" style="top:337px;width:544px;background:#ececf0"></div>
<div style="left:56px;top:430px">Method: monad.example/garden</div>
<div style="left:56px;top:514px">Monad</div><div style="right:56px;top:514px">Sample: invented data</div>
</div>`;

const browser = await chromium.launch({
  executablePath: chrome,
});
const page = await browser.newPage({
  viewport: {
    height: 700,
    width: 1200,
  },
});
await page.setContent(html);
await page.evaluate(() => document.fonts.ready);
const outside = await page.evaluate((base) => {
  const claim = document.getElementById("claim");
  claim.style.top = "0px";
  claim.style.top = `${base - claim.querySelector("i").getBoundingClientRect().bottom}px`;
  return [
    ...document.querySelectorAll("#cover > *"),
  ].filter((part) => {
    const box = part.getBoundingClientRect();
    return box.left < 55 || box.right > 1145 || box.bottom > 585;
  }).length;
}, base);
console.log({
  claim: Number(claim.toFixed(1)),
  outside,
});
await page.locator("#cover").screenshot({
  path: out,
});
await browser.close();
