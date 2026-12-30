// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs"; import { mkdirSync } from "node:fs";
const J = process.env.CLAUDE_JOB_DIR + "/tmp", O = J + "/out/first"; mkdirSync(O, { recursive: true });
const b = await start();
for (const v of ["before", "after"]) for (const c of ["evidence", "product", "brand"]) for (const w of [320, 390, 895, 896, 1024, 1199, 1200, 1440, 1920]) {
  await b.size(w, w < 500 ? 844 : 900); await b.media({ "prefers-color-scheme": "light" });
  await b.open(`file://${J}/site/${v}/page.html`, `document.documentElement.dataset.context="${c}"`);
  await b.shot(`${O}/${v}-${c}-${w}.png`);
}
b.stop();
