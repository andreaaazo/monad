// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { launch, PIN } from "./cdp.mjs";

const b = await launch(PIN);
const P2 =
  "with monados, from the power on to the passphrase. Median of 3 boots of a virtual machine with UEFI.";
const fixA = ".result{align-content:start;align-self:start}";
const M = `[...document.querySelectorAll('.result')].map(r=>{const c=r.querySelector('[class^=type-claim]'),p=r.lastElementChild;const g=document.createRange();const tn=p.querySelector('p')||p;g.selectNodeContents(tn);const L=[...g.getClientRects()];const t=Math.min(...L.map(x=>x.top)),bt=Math.max(...L.map(x=>x.bottom));const n=new Set(L.map(x=>Math.round(x.top))).size;const cs=getComputedStyle(p);const lh=parseFloat(cs.lineHeight);const a=c.getBoundingClientRect();return 'claim '+Math.round(a.height*10)/10+' ink of '+n+' lines '+Math.round(((n-1)*lh+13.1)*10)/10+' proofW '+Math.round(p.getBoundingClientRect().width)+' top '+Math.round(a.top)+'/'+Math.round(t)+' foot '+Math.round(a.bottom)+'/'+Math.round(bt)}).join(' || ')+' scrollW '+document.documentElement.scrollWidth`;
const set = (p) =>
  `document.querySelector('.result > :last-child').textContent=${JSON.stringify(p)};1`;
const css = (t) =>
  `document.head.append(Object.assign(document.createElement('style'),{textContent:${JSON.stringify(t)}}));1`;
const cases = [
  [
    "b1-grid",
    [
      css("body{display:grid;min-height:100vh}"),
      set(P2),
    ],
  ],
  [
    "b1-grid3",
    [
      css("body{display:grid;min-height:100vh}"),
    ],
  ],
  [
    "b1-grid-fix",
    [
      css("body{display:grid;min-height:100vh}" + fixA),
      set(P2),
    ],
  ],
  [
    "b2-45",
    [
      css("body>*{max-width:45rem}"),
    ],
  ],
  [
    "b2-40",
    [
      css("body>*{max-width:40rem}"),
    ],
  ],
  [
    "b2-53",
    [
      css("body>*{max-width:53rem}"),
    ],
  ],
  [
    "b2-60",
    [
      css("body>*{max-width:60rem}"),
    ],
  ],
  [
    "b4-margin",
    [
      css("p{margin-block:1em}"),
      set(P2),
    ],
  ],
  [
    "b4-margin-fix",
    [
      css("p{margin-block:1em}.result > *, .value > *{margin:0}"),
      set(P2),
    ],
  ],
  [
    "b4-reader",
    [
      css(
        "*{letter-spacing:.12em!important;word-spacing:.16em!important;line-height:1.5!important}p{margin-block-end:2em!important}",
      ),
      set(P2),
    ],
  ],
  [
    "b4-reader-div",
    [
      css(
        "*{letter-spacing:.12em!important;word-spacing:.16em!important;line-height:1.5!important}p{margin-block-end:2em!important}",
      ),
      set(P2),
      "for(const e of document.querySelectorAll('.result p')){const d=document.createElement('div');d.className=e.className;d.append(...e.childNodes);e.replaceWith(d)};1",
    ],
  ],
  [
    "b5-two",
    [
      "document.querySelector('.result').insertAdjacentHTML('beforeend','<p>Each boot starts from a disk that was never read.</p>');1",
    ],
  ],
  [
    "b3-uneven",
    [
      "const r=document.querySelector('.result'),q=r.cloneNode(true);r.after(q);q.querySelector('.value > *').textContent='15 s';q.querySelector('.value > *').className='type-claim-2';q.lastElementChild.textContent='with the NixOS default, on the same machine. Median of 3 boots of a virtual machine with UEFI.';1",
    ],
  ],
];
try {
  for (const [n, js] of cases) {
    const p = await b.page("file://" + process.argv[2], {
      h: 900,
      w: 1440,
    });
    for (const j of js) await p.eval(j);
    await p.settle();
    console.log(n.padEnd(15), await p.eval(M));
    await p.shot(`${process.argv[3]}/${n}.png`);
    await p.close();
  }
} finally {
  b.close();
}
