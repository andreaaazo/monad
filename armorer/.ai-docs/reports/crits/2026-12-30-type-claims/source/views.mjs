// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { launch, PIN } from "./cdp.mjs";

const b = await launch(PIN);
const U = "file://" + process.argv[2];
const M = `(()=>{const o=[];for(const r of document.querySelectorAll('.result')){const c=r.querySelector('[class^=type-claim]').getBoundingClientRect(),p=r.lastElementChild,g=document.createRange();g.selectNodeContents(p);const n=new Set([...g.getClientRects()].map(x=>Math.round(x.top))).size;const s=getComputedStyle(p);const lh=parseFloat(s.lineHeight),fs=parseFloat(s.fontSize);const ink=(n-1)*lh+fs*.7273;const pb=p.getBoundingClientRect();o.push({h:Math.round(c.height*10)/10,n,ink:Math.round(ink*10)/10,tall:c.height>ink+.6,left:c.left<-.5,cover:c.right>pb.left+.5&&c.bottom>pb.top+.5})}return {o,scroll:document.documentElement.scrollWidth>innerWidth}})()`;
const css = (t) =>
  `document.head.append(Object.assign(document.createElement('style'),{textContent:${JSON.stringify(t)}}));1`;
const SP =
  "*{letter-spacing:.12em!important;word-spacing:.16em!important;line-height:1.5!important}p{margin-block-end:2em!important}";
const V = [
  [
    "plain",
    [],
  ],
  [
    "grid parent",
    [
      css("body{display:grid;min-height:100vh}"),
    ],
  ],
  [
    "p margin",
    [
      css("p{margin-block:1em}"),
    ],
  ],
  [
    "reader",
    [
      css(SP),
    ],
  ],
  [
    "product",
    [
      "document.documentElement.dataset.context='product';1",
    ],
  ],
  [
    "widest value",
    [
      "document.querySelector('.type-claim-3').textContent='+1,234 MiB/s';1",
    ],
  ],
  [
    "two lines",
    [
      "for(const r of document.querySelectorAll('.result'))r.lastElementChild.textContent='with monados, from the power on to the passphrase. Median of 3 boots of a virtual machine with UEFI.';1",
    ],
  ],
];
let bad = 0,
  n = 0;
try {
  await Promise.all(
    [
      16,
      32,
    ].flatMap((fs) =>
      V.map(async ([name, js]) => {
        const p = await b.page("about:blank", {
          h: 900,
          w: 1440,
        });
        await p.S("Page.setFontSizes", {
          fontSizes: {
            fixed: 13,
            standard: fs,
          },
        });
        const l = new Promise((r) => setTimeout(r, 900));
        await p.S("Page.navigate", {
          url: U,
        });
        await l;
        for (const j of js) await p.eval(j);
        await p.settle();
        for (const w of [
          320,
          360,
          367,
          368,
          390,
          600,
          768,
          895,
          896,
          1000,
          1024,
          1199,
          1200,
          1280,
          1440,
          1920,
        ]) {
          await p.size(w, 900);
          await p.settle();
          const r = await p.eval(M);
          n++;
          if (r.scroll || r.o.some((x) => x.tall || x.left || x.cover)) {
            bad++;
            console.log("BAD", fs, name, w, JSON.stringify(r));
          }
        }
        await p.close();
      }),
    ),
  );
  console.log(n, "views,", bad, "bad");
} finally {
  b.close();
}
