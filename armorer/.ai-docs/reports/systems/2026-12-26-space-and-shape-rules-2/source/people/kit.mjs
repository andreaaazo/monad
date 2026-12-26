// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import path from "node:path";

const [, , words, out] = process.argv;
if (!words || !out) throw new Error("usage: node kit.mjs <words.js> <folder>");
if (fs.existsSync(out)) throw new Error(`${out} is there already`);
const from = path.join(import.meta.dirname, "..");
fs.mkdirSync(path.join(out, "people"), {
  recursive: true,
});
fs.mkdirSync(path.join(out, "fonts"));
for (const file of [
  "proposed.css",
  "layout.css",
  "after.css",
  "drawn.css",
])
  fs.copyFileSync(path.join(from, file), path.join(out, file));
for (const file of [
  "people.html",
  "people.css",
  "people.js",
])
  fs.copyFileSync(
    path.join(from, "people", file),
    path.join(out, "people", file),
  );
fs.copyFileSync(words, path.join(out, "people", "words.js"));
const taken = (file, folder) =>
  fs
    .readFileSync(path.join(from, file), "utf8")
    .replace(/url\("([^"]+)"\)/g, (_, address) => {
      fs.copyFileSync(
        path.join(from, address),
        path.join(out, folder, path.basename(address)),
      );
      return `url("${folder ? `${folder}/` : ""}${path.basename(address)}")`;
    });
fs.writeFileSync(path.join(out, "tokens.css"), taken("tokens.css", ""));
fs.writeFileSync(path.join(out, "base.css"), taken("base.css", "fonts"));
console.log(`the tests are in ${path.join(out, "people", "people.html")}`);
