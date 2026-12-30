// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs"; import { mkdirSync } from "node:fs";
const J = process.env.CLAUDE_JOB_DIR + "/tmp", O = J + "/out/boxes"; mkdirSync(O, { recursive: true });
const wraps = { none: "", row: "display:flex", "row,flex:1": "display:flex", "row+side": "display:flex;gap:28px", column: "display:flex;flex-direction:column;align-items:flex-start", "column,flex:1": "display:flex;flex-direction:column;align-items:flex-start", grid: "display:grid;justify-items:start", inline: "display:inline-block", fit: "width:fit-content", float: "float:left" };
const b = await start(); await b.media({ "prefers-color-scheme": "light" });
const cases = [["before", ""], ["after", ""], ["after", "inline-size:100%"]];
for (const w of [896, 1200]) for (const [v, fix] of cases) {
  await b.size(w, 900); const row = [];
  for (const [n, css] of Object.entries(wraps)) {
    await b.open(`file://${J}/site/${v}/page.html`, `{const r=[...document.querySelectorAll('.result')];r[1].remove();const box=document.createElement('div');box.style=${JSON.stringify(css)};r[0].before(box);box.append(r[0]);if(${JSON.stringify(n)}.includes('flex:1'))r[0].style.flex='1';if(${JSON.stringify(n)}==='row+side'){const s=document.createElement('p');s.textContent='A note beside';box.append(s)};r[0].style.cssText+=${JSON.stringify(";" + fix)}}`);
    row.push(n + " " + (await b.evaluate("document.querySelector('.value').getBoundingClientRect().width.toFixed(0)+'/'+document.querySelector('.result>:not(.value)').getBoundingClientRect().width.toFixed(0)")));
    if (w === 1200 && n === "column") await b.shot(`${O}/${v}${fix ? "-fixed" : ""}-column-${w}.png`);
  }
  console.log(w, v, fix || "-", "|", row.join(" | "));
}
b.stop();
