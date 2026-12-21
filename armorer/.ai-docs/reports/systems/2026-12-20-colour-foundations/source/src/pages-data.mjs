// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { copyFileSync, readFileSync, writeFileSync } from "node:fs";

const v = process.argv[2] ?? "tent-neutral";
const o = new URL(`../out/${v}/`, import.meta.url).pathname,
  p = new URL("../pages/", import.meta.url).pathname;
const views = JSON.parse(readFileSync(o + "views.json", "utf8")),
  matrix = JSON.parse(readFileSync(o + "matrix.json", "utf8"));
const light = JSON.parse(
  readFileSync(o + "tokens/theme/light.tokens.json", "utf8"),
);
const desc = {};
const walk = (n, path) => {
  if (n.$value !== undefined) {
    desc[path.replace(".$root", "")] = n.$description;
    return;
  }
  for (const [k, c] of Object.entries(n))
    if (!k.startsWith("$") || k === "$root") walk(c, path ? path + "." + k : k);
};
walk(light.color, "color");
writeFileSync(
  p + "data.js",
  "window.SYS = " +
    JSON.stringify({
      desc,
      matrix,
      variant: v,
      views,
    }) +
    ";\n",
);
copyFileSync(o + "armorer.css", p + "armorer.css");
console.log("pages data", v, Object.keys(desc).length, "roles");
