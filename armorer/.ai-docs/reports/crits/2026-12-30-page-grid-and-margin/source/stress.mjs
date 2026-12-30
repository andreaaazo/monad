// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs"; import { mkdirSync } from "node:fs";
const J = process.env.CLAUDE_JOB_DIR + "/tmp", O = J + "/out/stress"; mkdirSync(O, { recursive: true });
const b = await start(); await b.media({ "prefers-color-scheme": "light" });
for (const v of ["before", "after"]) for (const [p, ws] of Object.entries({ long: [390, 896, 1024, 1200, 1440], "long-table": [1024, 1200], names: [390, 896, 1024, 1440], prose: [768, 895, 896, 1440], sections: [896, 1024, 1440] })) for (const w of ws) {
  await b.size(w, 900); await b.open(`file://${J}/site/${v}/${p}.html`); await b.shot(`${O}/${v}-${p}-${w}.png`);
  const o = await b.evaluate("document.documentElement.scrollWidth-document.documentElement.clientWidth"); if (o) console.log(v, p, w, "over", o);
}
b.stop();
