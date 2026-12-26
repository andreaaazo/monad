// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import path from "node:path";

const S = path.resolve(process.argv[2]);
const { browser } = await import(`${S}/shoot.mjs`);
const out = [];
for (const text of [
  +process.argv[3],
]) {
  const b = await browser({
    text,
  });
  for (const long of [
    "",
    "1",
  ])
    for (const [w, hs] of [
      [
        320,
        [
          256,
          480,
          568,
          640,
          720,
          844,
        ],
      ],
      [
        390,
        [
          480,
          560,
          640,
          667,
          740,
          780,
          812,
          844,
          896,
        ],
      ],
      [
        768,
        [
          600,
          800,
          1024,
        ],
      ],
      [
        844,
        [
          390,
          412,
        ],
      ],
      [
        1440,
        [
          600,
          720,
          800,
          900,
          1080,
        ],
      ],
    ])
      for (const h of hs) {
        const p = await b.page({
          height: h,
          width: w,
        });
        await p.open(
          `file://${S}/screen.html?page=files&rules=after&open=menu&long=${long}`,
        );
        for (
          let t = 0;
          t < 60 &&
          !(await p.evaluate(
            "document.documentElement.dataset.ready === 'yes'",
          ));
          t += 1
        )
          await new Promise((r) => setTimeout(r, 40));
        const r = await p.evaluate(`(() => {
          const m = document.querySelector('.menu'); if (!m || m.hidden) return { state: 'none' };
          const ul = m.querySelector('ul'); const box = ul.getBoundingClientRect(); const clip = Math.min(box.bottom, m.getBoundingClientRect().bottom, innerHeight);
          const lines = []; const walk = document.createTreeWalker(ul, NodeFilter.SHOW_TEXT);
          while (walk.nextNode()) { const g = document.createRange(); g.selectNodeContents(walk.currentNode); const fs = parseFloat(getComputedStyle(walk.currentNode.parentElement).fontSize);
            for (const q of g.getClientRects()) { const mid = (q.top + q.bottom) / 2; lines.push([mid - 0.36 * fs, mid + 0.36 * fs]); } }
          const hidden = lines.filter(([a]) => a >= clip - 0.5).length, cut = lines.filter(([a, z]) => a < clip - 0.5 && z > clip + 0.5);
          const share = cut.length ? (clip - cut[0][0]) / (cut[0][1] - cut[0][0]) : null;
          return { state: hidden + cut.length === 0 ? 'whole' : cut.length ? 'letters' : 'clean', hidden: hidden + cut.length, of: lines.length, share, fills: m.classList.contains('fills') };
        })()`);
        out.push({
          h,
          long: !!long,
          text,
          w,
          ...r,
        });
        await p.close();
      }
  await b.close();
}
for (const o of out)
  if (o.state !== "whole")
    console.log(
      o.text,
      o.long ? "24 entries" : "5 entries",
      `${o.w}x${o.h}`,
      o.state,
      `${o.hidden} of ${o.of} lines hidden`,
      o.share == null ? "" : `share of the letters seen ${o.share.toFixed(2)}`,
      o.fills ? "fills" : "",
    );
const cutv = out.filter((o) =>
  [
    "letters",
    "clean",
  ].includes(o.state),
);
console.log(
  "views",
  out.length,
  "cut",
  cutv.length,
  "clean cut",
  cutv.filter((o) => o.state === "clean").length,
);
