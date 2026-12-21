// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";
import { cmax, hexOf, inGamut, neutral } from "../src/rule.mjs";

const root = new URL("..", import.meta.url).pathname;
const read = (p) => JSON.parse(readFileSync(root + p, "utf8"));
const prim = read("tokens/primitive.tokens.json").primitive;
const views = read("out/views.json");
const { rules } = read("tokens/contrast.json");
const out = [];
const log = (s) => {
  out.push(s);
  console.log(s);
};

log("# T1. The neutral rule against the signed neutrals");
let same = 0,
  steps = Object.keys(prim.neutral).filter((k) => !k.startsWith("$"));
for (const s of steps) {
  const signed = prim.neutral[s].$value.components,
    gen = neutral(Number(s) / 100);
  const eq = signed.every((v, i) => v === gen[i]);
  if (eq) same++;
  else log(`neutral.${s}: signed ${signed} generated ${gen}`);
}
log(
  `${same} of ${steps.length} neutrals equal, component by component, to neutral(L) with C rounded to 4 decimals and H to 2`,
);
const used = new Set();
for (const v of [
  "light",
  "dark",
  "brand",
])
  for (const r of Object.values(views[v]))
    if (r.ref.startsWith("primitive.neutral.")) used.add(r.ref.split(".")[2]);
const listed = new Set(steps);
log(
  `steps used by roles: ${used.size}; listed: ${listed.size}; equal sets: ${
    [
      ...used,
    ].every((s) => listed.has(s)) &&
    [
      ...listed,
    ].every((s) => used.has(s))
  }`,
);

const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
const lc = (f, b) => Number(APCAcontrast(sRGBtoY(rgb(f)), sRGBtoY(rgb(b))));
const px = (a, w) => Number(fontLookupAPCA(a)[w / 100]);
const passes = (r, f, b) => {
  const a = Math.abs(lc(f, b));
  if (r.use === "body") return a >= 75 && px(a, r.weight) <= r.size;
  if (r.use === "text") return a >= 45 && px(a, r.weight) <= r.size;
  if (r.use === "large") return a <= 90 && px(a, r.weight) <= r.size;
  if (r.use === "spot") return a >= 30 && px(a + 20, r.weight) <= r.size;
  return a >= 45;
};
const grid = [
  ...Array(89).keys(),
].map((i) => (i + 11) / 100);

log(
  "\n# T2 and T3. Is each signed step the least-contrast step that passes its rules?",
);
log(
  "role | view | signed | least-contrast passing | same | signed Lc on its first ground",
);
const rows = [];
for (const view of [
  "light",
  "dark",
]) {
  for (const [role, v] of Object.entries(views[view])) {
    const own = rules.filter(
      (r) =>
        r.fg === role &&
        (
          r.views ?? [
            "light",
            "dark",
            "brand",
          ]
        ).includes(view),
    );
    if (!own.length) continue;
    const ref = v.ref;
    let family, cand;
    if (ref.startsWith("primitive.neutral.")) {
      family = "neutral";
      cand = (L) => neutral(L);
    } else if (ref.startsWith("primitive.chromatic.")) {
      const [, , h] = ref.split(".");
      const [, C, H] = prim.chromatic[h][ref.split(".")[3]].$value.components;
      family = `chromatic H ${H} C ${C}`;
      cand = (L) => [
        L,
        C,
        H,
      ];
    } else continue;
    const L0 = v.oklch[0];
    const g0 = views[view][own[0].on[0]];
    const side = Math.sign(L0 - g0.oklch[0]);
    const ok = grid.filter(
      (L) =>
        Math.sign(L - g0.oklch[0]) === side &&
        inGamut(...cand(L)) &&
        own.every((r) =>
          r.on.every((g) => passes(r, hexOf(...cand(L)), views[view][g].hex)),
        ),
    );
    const least = side > 0 ? Math.min(...ok) : Math.max(...ok);
    const lc0 = lc(v.hex, g0.hex);
    rows.push({
      family,
      lc: Math.round(lc0 * 10) / 10,
      least,
      role,
      same: Math.abs(least - L0) < 1e-9,
      signed: L0,
      view,
    });
    log(
      `${role} | ${view} | ${family} L ${L0} | L ${least} | ${Math.abs(least - L0) < 1e-9 ? "yes" : "no"} | Lc ${lc0.toFixed(1)}`,
    );
  }
}
const n = rows.length,
  m = rows.filter((r) => r.same).length;
log(
  `\n${m} of ${n} measured roles sit exactly at the least-contrast step their rules allow; ${n - m} hold headroom`,
);
const chrom = rows.filter((r) => r.family.startsWith("chromatic"));
log(
  `chromatic: ${chrom.filter((r) => r.same).length} of ${chrom.length} at the least-contrast L`,
);

log("\n# Shares of the sRGB maximum chroma of the authored chromatic steps");
for (const [h, ls] of Object.entries(prim.chromatic))
  for (const [l, t] of Object.entries(ls)) {
    if (l.startsWith("$")) continue;
    const [L, C, H] = t.$value.components;
    log(
      `chromatic.${h}.${l}: C ${C} of Cmax ${cmax(L, H).toFixed(4)} = ${((100 * C) / cmax(L, H)).toFixed(2)}%`,
    );
  }

log("\n# Hierarchy held by the signed pins");
for (const view of [
  "light",
  "dark",
]) {
  const page = views[view]["color.surface.page"].hex;
  const t = (k) => lc(views[view][k].hex, page);
  log(
    `${view}: text.primary Lc ${t("color.text.primary").toFixed(1)}, text.secondary ${t("color.text.secondary").toFixed(1)}, ΔLc ${(Math.abs(t("color.text.primary")) - Math.abs(t("color.text.secondary"))).toFixed(1)}; series 1..4 Lc ${[
      "1",
      "2",
      "3",
      "4",
    ]
      .map((i) => t("color.data.series." + i).toFixed(1))
      .join(", ")}`,
  );
}
writeFileSync(root + "work/engine-trials.txt", out.join("\n") + "\n");
writeFileSync(
  root + "work/engine-trials.json",
  JSON.stringify(rows, null, 1) + "\n",
);
