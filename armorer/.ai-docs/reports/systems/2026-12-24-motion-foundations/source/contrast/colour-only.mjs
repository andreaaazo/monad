// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import path from "node:path";

const folder = process.argv[2];
const change = (name, work) => {
  const file = path.join(folder, name);
  const data = JSON.parse(fs.readFileSync(file, "utf8"));
  work(data);
  fs.writeFileSync(file, JSON.stringify(data, null, 2));
};
const still = (list) => list.filter(({ $ref }) => !$ref.startsWith("motion/"));
change("armorer.resolver.json", (document) => {
  delete document.sets.constant;
  delete document.modifiers.motion;
  for (const { contexts } of Object.values(document.modifiers))
    for (const name of Object.keys(contexts))
      contexts[name] = still(contexts[name]);
  document.resolutionOrder = document.resolutionOrder.filter(
    ({ $ref }) => !/constant|motion/.test($ref),
  );
});
change("primitive.tokens.json", ({ primitive }) => {
  delete primitive.curve;
});
