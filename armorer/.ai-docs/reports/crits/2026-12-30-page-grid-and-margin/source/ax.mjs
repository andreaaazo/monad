// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { start } from "./cdp.mjs";
const S = "file://" + process.env.CLAUDE_JOB_DIR + "/tmp/site/after/";
const b = await start(["--force-renderer-accessibility"]); await b.size(1024, 900);
for (const n of ["w-long", "w-long-box"]) { await b.open(S + n + ".html");  await b.t("Accessibility.enable");
  const { nodes } = await b.t("Accessibility.getFullAXTree"); const seen = nodes.filter((x) => !x.ignored && ["heading", "table", "row", "columnheader", "rowheader", "cell", "LayoutTable"].includes(x.role?.value)).map((x) => x.role.value + ":" + (x.name?.value ?? "")); console.log(n, seen.length, seen.slice(0, 12).join(" | ")); }
b.stop();
