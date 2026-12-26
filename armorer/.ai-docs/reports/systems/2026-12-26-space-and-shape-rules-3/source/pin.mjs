// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import path from "node:path";

const here = import.meta.dirname;
const file = path.join(here, "pinned.css");
const pins = {
  active: "pressed",
  "focus-visible": "focus",
  "focus-within": "focus",
  hover: "pointer",
};
const made = fs
  .readFileSync(path.join(here, "after.css"), "utf8")
  .replace(
    /:(hover|active|focus-visible|focus-within)\b/g,
    (_, name) => `:is(:${name}, [data-s~="${pins[name]}"])`,
  );
if (process.argv[2] === "check") {
  const held = fs.existsSync(file) ? fs.readFileSync(file, "utf8") : "";
  if (held !== made)
    throw new Error("pinned.css is not what after.css gives: run pin.mjs");
  console.log("pinned.css is what after.css gives");
} else fs.writeFileSync(file, made);
