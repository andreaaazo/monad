// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs"; import { mkdirSync } from "node:fs";
const J = process.env.CLAUDE_JOB_DIR + "/tmp", O = J + "/out/final"; mkdirSync(O, { recursive: true });
const b = await start(); await b.media({ "prefers-color-scheme": "light" });
for (const c of ["evidence", "product", "brand"]) for (const w of [320, 390, 895, 896, 1024, 1199, 1200, 1440, 1920]) { await b.size(w, 900); await b.open(`file://${J}/site/final/page.html`, c === "evidence" ? "0" : `document.documentElement.dataset.context=${JSON.stringify(c)}`); await b.shot(`${O}/page-${c}-${w}.png`); }
for (const [n, ws] of [["wide", [390, 896, 1024, 1200, 1440]], ["named", [390, 1024, 1200, 1440]]]) for (const w of ws) { await b.size(w, 900); await b.open(`file://${J}/site/final/${n}.html`); await b.shot(`${O}/${n}-${w}.png`); }
b.stop();
