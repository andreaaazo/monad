// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
// Draws the first pair of the page in a flex column that takes the width of what it holds.
import { start } from "./cdp.mjs"; import { mkdirSync } from "node:fs";
const J = process.env.CLAUDE_JOB_DIR + "/tmp", O = J + "/out/column"; mkdirSync(O, { recursive: true });
const b = await start(); await b.media({ "prefers-color-scheme": "light" }); await b.size(1200, 900);
for (const v of ["before", "after", "final"]) { await b.open(`file://${J}/site/${v}/page.html`, "{const r=document.querySelector('.result'),x=document.createElement('div');x.style='display:flex;flex-direction:column;align-items:flex-start';r.before(x);x.append(r)}"); await b.shot(`${O}/${v}.png`); console.log(v, await b.evaluate("[...document.querySelector('.result').children].map(e=>e.getBoundingClientRect().width).join('/')")); }
b.stop();
