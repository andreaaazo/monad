// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs"; import { mkdirSync, writeFileSync } from "node:fs";
const J = process.env.CLAUDE_JOB_DIR + "/tmp", O = J + "/out/sweep"; mkdirSync(O, { recursive: true });
const b = await start(); const read = `(()=>{const r=(e)=>{const g=document.createRange();g.selectNodeContents(e);return g.getBoundingClientRect()};const q=(s)=>document.querySelector(s);const c=[...document.querySelectorAll('.value>div')];const pr=[...document.querySelectorAll('.result>:not(.value)')];const de=document.documentElement;return {w:innerWidth,room:de.clientWidth,over:de.scrollWidth-de.clientWidth,margin:parseFloat(getComputedStyle(document.body).paddingLeft),seam:pr[0].getBoundingClientRect().left,title:r(q('h1')).left,titleH:r(q('h1')).height,titleSize:parseFloat(getComputedStyle(q('h1')).fontSize),col:q('.value').getBoundingClientRect().width,proof:pr[0].getBoundingClientRect().width,left:Math.min(...c.map(e=>r(e).left)),claims:c.map(e=>+e.getBoundingClientRect().height.toFixed(2)),right:de.clientWidth-Math.max(...pr.map(e=>r(e).right))}})()`;
const rows = [];
for (const v of ["before", "after"]) for (const c of ["evidence", "product", "brand"]) for (const p of c === "evidence" ? ["page", "long"] : ["page"]) {
  await b.size(320, 900); await b.open(`file://${J}/site/${v}/${p}.html`, `document.documentElement.dataset.context="${c}"`);
  for (let w = p === "long" ? 896 : 320; w <= 1960; w += w >= 880 && w <= 1220 ? 1 : 8) { await b.size(w, 900); rows.push({ v, c, p, ...(await b.evaluate(read)) }); }
}
writeFileSync(O + "/sweep.json", JSON.stringify(rows)); b.stop();
