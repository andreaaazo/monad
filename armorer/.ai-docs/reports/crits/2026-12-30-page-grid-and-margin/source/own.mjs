// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs";
const S = "file://" + process.env.CLAUDE_JOB_DIR + "/tmp/site/after/page.html"; const b = await start();
for (const css of ["--page-margin: 2rem", "--page-margin: 5rem", "--page-measure: 40rem"]) for (const w of [1100, 1199, 1200, 1300]) { await b.size(w, 900); await b.open(S);
  console.log(css, w, await b.evaluate(`(()=>{const s=document.createElement('style');s.textContent='@media screen and (width >= 75rem){:root{${css}}}';document.head.append(s);return getComputedStyle(document.body).paddingLeft+' '+document.querySelector('.value').getBoundingClientRect().width+' '+document.querySelector('.result').lastElementChild.getBoundingClientRect().left})()`)); }
b.stop();
