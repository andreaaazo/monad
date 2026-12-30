// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs"; import { mkdirSync } from "node:fs";
const J = process.env.CLAUDE_JOB_DIR + "/tmp", O = J + "/out/more"; mkdirSync(O, { recursive: true });
const u = (v, p) => `file://${J}/site/${v}/${p}.html`, V = ["before", "after"];
const jobs = {
  dark: async () => { const b = await start(); await b.media({ "prefers-color-scheme": "dark" }); for (const v of V) for (const c of ["evidence", "product"]) for (const w of [390, 1024, 1440]) { await b.size(w, 844); await b.open(u(v, "page"), `document.documentElement.dataset.context="${c}"`); await b.shot(`${O}/${v}-dark-${c}-${w}.png`); } b.stop(); },
  large: async () => { const b = await start(["--blink-settings=defaultFontSize=32"]); await b.media({ "prefers-color-scheme": "light" }); for (const v of V) for (const w of [320, 1440, 1792, 1920, 2400]) { await b.size(w, 900); await b.open(u(v, "page")); await b.shot(`${O}/${v}-text200-${w}.png`); } b.stop(); },
  paper: async () => { const b = await start(); for (const v of V) for (const p of ["page", "long", "names"]) { await b.size(1200, 900); await b.open(u(v, p)); await b.pdf(`${O}/${v}-paper-${p}.pdf`); } b.stop(); },
  bar: async () => { const b = await start(["--show"]); await b.media({ "prefers-color-scheme": "light" }); for (const v of V) for (const w of [896, 1199, 1200, 1215]) { await b.size(w, 500); await b.open(u(v, "long"), "document.documentElement.style.overflowY='scroll'"); console.log(v, w, await b.evaluate("[innerWidth,document.documentElement.clientWidth,getComputedStyle(document.body).paddingLeft,document.querySelector('.value').getBoundingClientRect().width,document.querySelector('.result>:not(.value)').getBoundingClientRect().width].join(' ')")); await b.shot(`${O}/${v}-bar-${w}.png`, false); } b.stop(); },
  forced: async () => { const b = await start(); await b.media({ "forced-colors": "active", "prefers-color-scheme": "dark" }); for (const v of V) { await b.size(1024, 900); await b.open(u(v, "page")); await b.shot(`${O}/${v}-forced-1024.png`); } b.stop(); },
};
await jobs[process.argv[2]]();
