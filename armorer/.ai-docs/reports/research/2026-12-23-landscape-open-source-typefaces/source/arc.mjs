// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

if (process.argv.length !== 5) {
  process.stderr.write(
    "usage: arc.mjs <apca-w3 package> <armorer.css> <measures.json>\n",
  );
  process.exit(64);
}
const [, , apca, stylesheet, measures] = process.argv;
const { APCAcontrast, fontLookupAPCA, sRGBtoY } = await import(
  pathToFileURL(`${apca}/src/apca-w3.js`)
);
const css = readFileSync(stylesheet, "utf8");
const families = JSON.parse(readFileSync(measures, "utf8"));
const BARLOW_X_HEIGHT = 0.506;
const SIGNED_WEIGHTS = {
  "text-display": 500,
  "text-primary": 400,
  "text-secondary": 500,
};
const VIEWS = {
  brand: /\[data-context="brand"\] \{([^}]*)\}/,
  dark: /\n {2}\[data-theme="dark"\] \{([^}]*)\}/,
  light: /:root, \[data-theme="light"\] \{([^}]*)\}/,
};
const rgb = (hex) =>
  [
    1,
    3,
    5,
  ].map((at) => Number.parseInt(hex.slice(at, at + 2), 16));
const contrast = (ink, ground) =>
  Number(APCAcontrast(sRGBtoY(rgb(ink)), sRGBtoY(rgb(ground))));
const print = (cells) => process.stdout.write(`| ${cells.join(" | ")} |\n`);

const pairs = Object.entries(VIEWS).flatMap(([view, block]) => {
  const colors = Object.fromEntries(
    [
      ...css.match(block)[1].matchAll(/--color-([\w-]+): (#[0-9A-F]{6})/g),
    ].map((found) => [
      found[1],
      found[2],
    ]),
  );
  return Object.keys(SIGNED_WEIGHTS).map((ink) => {
    const lc = contrast(colors[ink], colors["surface-page"]);
    const sizes = fontLookupAPCA(Math.abs(lc));
    return {
      at: {
        400: sizes[4],
        500: sizes[5],
        600: sizes[6],
        700: sizes[7],
      },
      ink,
      lc,
      view,
    };
  });
});

print([
  "View",
  "Ink",
  "Lc",
  "Barlow 400",
  "500",
  "600",
  "700",
]);
for (const { view, ink, lc, at } of pairs)
  print([
    view,
    ink,
    lc.toFixed(1),
    at[400],
    at[500],
    at[600],
    at[700],
  ]);

const text = pairs.filter(({ ink }) => ink !== "text-display");
print([
  "Serif",
  "Size ratio to Barlow",
  "9 px x-height at",
  ...text.map(({ view, ink }) => `${view} ${ink} at ${SIGNED_WEIGHTS[ink]}`),
]);
for (const { family, role, styles } of families) {
  if (role !== "serif") continue;
  const { x_height: xHeight, px_for_x_height_9: floor } = styles.regular;
  const ratio = BARLOW_X_HEIGHT / xHeight;
  print([
    family,
    ratio.toFixed(3),
    floor,
    ...text.map(({ at, ink }) => (at[SIGNED_WEIGHTS[ink]] * ratio).toFixed(1)),
  ]);
}
