// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { chroma, hexOf, hueOf } from "./rule.mjs";

const root = new URL("..", import.meta.url).pathname,
  routes = root + "../armorer-routes/B/";
const views = JSON.parse(readFileSync(root + "out/views.json", "utf8"));
const rules = {
  grey: () => 0,
  line: chroma.line,
  tent: chroma.tent,
};
const old = {
  "action-destructive": "action.destructive.pressed",
  "action-primary": "action.primary",
  "action-primary-hover": "action.primary.hover",
  "action-primary-pressed": "action.primary.pressed",
  "border-control": "border.control",
  "border-hairline": "border.structure",
  "data-series-1": "data.series.1",
  "focus-ring": "focus.ring",
  "mark-node": "mark.node",
  "mark-ring": "mark.ring",
  "state-error": "state.error",
  "state-info": "state.info",
  "state-success": "state.success",
  "state-warning": "state.warning",
  "surface-page": "surface.page",
  "surface-pressed": "surface.pressed",
  "surface-raised": "surface.raised",
  "text-disabled": "text.disabled",
  "text-display": "text.display",
  "text-inverse": "text.inverse",
  "text-primary": "text.primary",
  "text-secondary": "text.secondary",
};
for (const [variant, C] of Object.entries(rules)) {
  const hex = (e) => {
    const m = e.ref.match(/^primitive\.neutral\.(\d+)$/);
    if (!m) return e.hex;
    const L = Number(m[1]) / 100;
    return hexOf(L, C(L), hueOf(L));
  };
  const block = (sel, v) =>
    `${sel} {\n${Object.entries(old)
      .map(([o, n]) => `  --${o}: ${hex(views[v]["color." + n])};`)
      .join(
        "\n",
      )}\n  --surface-void: ${hex(views.brand["color.surface.page"])};\n}\n`;
  const dir = root + `screens/${variant}/`;
  mkdirSync(dir, {
    recursive: true,
  });
  writeFileSync(
    dir + "tokens.css",
    block(".t-light", "light") + block(".t-dark", "dark"),
  );
  const pal = {
    themes: Object.fromEntries(
      [
        "light",
        "dark",
      ].map((t) => [
        t,
        Object.fromEntries(
          [
            "surface/page",
            "surface/raised",
            "text/primary",
            "text/secondary",
            "border/hairline",
            "focus/ring",
            "state/error",
            "data/series-1",
          ].map((o) => {
            const e = views[t]["color." + old[o.replace("/", "-")]];
            const m = e.ref.match(/^primitive\.neutral\.(\d+)$/);
            const L = m ? Number(m[1]) / 100 : null;
            return [
              o,
              {
                hex: hex(e),
                oklch: m
                  ? [
                      L,
                      Math.round(C(L) * 1e4) / 1e4,
                      Math.round(hueOf(L) * 100) / 100,
                    ]
                  : e.oklch,
              },
            ];
          }),
        ),
      ]),
    ),
  };
  writeFileSync(
    dir + "palette.js",
    "window.PALETTE = " + JSON.stringify(pal) + ";\n",
  );
  for (const f of [
    "evidence.html",
    "product.html",
    "brand.html",
  ])
    copyFileSync(routes + f, dir + f);
  writeFileSync(
    dir + "fonts.css",
    readFileSync(routes + "fonts.css", "utf8").replaceAll(
      "../kit/",
      "../../kit/",
    ),
  );
}
console.log("compat screens: grey, line, tent");
