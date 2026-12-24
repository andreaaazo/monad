// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { at, choose, each, end, hold, open } from "./lab.mjs";

const out = process.argv[2];
fs.mkdirSync(out, {
  recursive: true,
});
const CURVES = {
  route: "cubic-bezier(.2,.7,.2,1)",
  sharp: "cubic-bezier(.16,1,.3,1)",
  soft: "cubic-bezier(.2,0,0,1)",
};
const cases = [
  160,
  200,
  240,
  300,
].flatMap((d) =>
  Object.entries(CURVES).map(([name, curve]) => ({
    curve,
    d,
    name,
  })),
);
await each(cases, async ({ d, name, curve }) => {
  const page = await open({
    css: `:root,[data-context]{--motion-arrive-duration:${d}ms;--motion-arrive-curve:${curve}}`,
    page: "product",
  });
  await hold(page);
  await choose(page, "network");
  const { x, y } = await page.locator('[data-run="network"]').boundingBox();
  for (let f = 0; f <= 18; f++) {
    await at(page, (f * 1000) / 60);
    await page.screenshot({
      clip: {
        height: 12,
        width: 52,
        x: x - 36,
        y: y + 30,
      },
      path: `${out}/${d}-${name}-${String(f).padStart(2, "0")}.png`,
    });
  }
  await page.close();
});
await end();
