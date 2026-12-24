// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { open, start } from "./cdp.mjs";

const P = 9482;
const c = await start(P);
const D = "mine/shots/";
fs.mkdirSync(D, {
  recursive: true,
});
const at = (s) =>
  `(()=>{const r=${s}.getBoundingClientRect();return [r.left+r.width/2,r.top+r.height/2,r.width,r.height]})()`;
const where = `(()=>{const e=document.activeElement;const b=e.closest('[data-blank]');return (e.textContent||e.getAttribute('aria-label')||e.tagName).trim().slice(0,24)+' ['+e.tagName+(e.className?'.'+e.className:'')+']'+(b?' BLANK opacity '+getComputedStyle(b).opacity:'')})()`;
try {
  for (const [w, h, q] of [
    [
      1440,
      900,
      0,
    ],
    [
      1440,
      900,
      150,
    ],
    [
      1440,
      900,
      300,
    ],
    [
      390,
      844,
      0,
    ],
    [
      390,
      844,
      250,
    ],
    [
      390,
      844,
      -250,
    ],
    [
      1024,
      768,
      0,
    ],
    [
      1024,
      768,
      200,
    ],
    [
      768,
      1024,
      -200,
    ],
  ]) {
    const t = await open(P, "out/product.html", w, h);
    await t.ev(
      `window.L=[];document.querySelectorAll('button,input').forEach(b=>b.addEventListener('click',()=>L.push((b.textContent||b.parentElement.textContent).trim().slice(0,30))));document.querySelector('[data-opens=menu]').scrollIntoView({block:'center'});scrollBy(0,${q})`,
    );
    await t.sleep(200);
    const m = await t.ev(at("document.querySelector('[data-opens=menu]')"));
    await t.click(m[0], m[1]);
    await t.ev("L.length=0");
    const list = JSON.parse(
      await t.ev(
        `JSON.stringify([...document.querySelectorAll('[data-blank] button,[data-blank] input,button[data-blank]')].map(e=>{const r=e.getBoundingClientRect();const x=r.left+r.width/2,y=r.top+r.height/2;return [e.textContent.trim()||e.parentElement.textContent.trim()||e.getAttribute('aria-label'),x,y,document.elementFromPoint(x,y)===e&&!e.disabled]}))`,
      ),
    );
    const v = list.filter((l) => l[3]);
    console.log(
      w,
      h,
      q,
      "open",
      await t.ev("document.getElementById('menu').matches(':popover-open')"),
      "blank controls",
      list.length,
      "answering",
      v.map((x) => x[0]).join(" | "),
    );
    if (v.length) {
      await t.shot(D + `blank-${w}-${q}.png`);
      const u = v[v.length - 1];
      await t.click(u[1], u[2]);
      console.log(
        "   clicked empty ground at",
        u[1],
        u[2],
        "fired",
        await t.ev("JSON.stringify(L)"),
      );
    }
  }
  for (const forced of [
    false,
    true,
  ]) {
    const t = await open(P, "out/product.html", 1440, 1500, {
      forced,
    });
    const probe = `JSON.stringify((()=>{const l=document.querySelectorAll('.run')[4];const r=l.querySelector('.ring');const a=getComputedStyle(l),b=getComputedStyle(r);return {ground:a.backgroundColor,line:a.borderBottomWidth,ring:b.borderTopWidth,ringC:b.borderTopColor}})())`;
    const b = await t.ev(probe);
    const p = await t.ev(at("document.querySelectorAll('.run')[4]"));
    await t.shot(D + `row-rest-${forced}.png`);
    await t.move(p[0], p[1]);
    await t.sleep(200);
    await t.shot(D + `row-hover-${forced}.png`);
    console.log(
      "row real hover forced",
      forced,
      "rest",
      b,
      "hover",
      await t.ev(probe),
      "specimen .hover ring",
      await t.ev(
        `getComputedStyle(document.querySelector('.run.hover .ring')).borderTopWidth`,
      ),
    );
    await t.click(p[0], p[1]);
    console.log(
      " after choosing Network: checked",
      await t.ev(
        `document.querySelector('input[name=run]:checked').getAttribute('aria-label')`,
      ),
      "row marked",
      await t.ev(`document.querySelector('.run.on').dataset.group`),
    );
  }
} finally {
  c.kill();
}
process.exit(0);
