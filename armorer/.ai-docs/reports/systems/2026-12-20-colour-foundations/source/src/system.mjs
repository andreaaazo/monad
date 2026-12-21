// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";
import { cmax, hexOf, inGamut, neutral } from "./rule.mjs";

const rule = process.argv[2] ?? "tent";
const raised = process.argv[3] ?? "neutral";
const out = new URL(`../out/${rule}-${raised}/`, import.meta.url).pathname;
mkdirSync(out + "tokens/theme", {
  recursive: true,
});
mkdirSync(out + "tokens/context", {
  recursive: true,
});

const brand = {
  accent: {
    d: "Resonance Ember, immutable: the rare warm counterpoint of artwork. No semantic token aliases it.",
    name: "Resonance Ember",
    oklch: [
      0.664587963,
      0.094639557,
      58.81,
    ],
  },
  paper: {
    d:
      "Paper White, immutable: the light endpoint of the neutrals. " +
      (raised === "paper"
        ? "Aliased by the raised face and inverse text of the light theme."
        : "No semantic token aliases it; the light surfaces derive from it."),
    name: "Paper White",
    oklch: [
      0.9934,
      0.00448,
      314.81,
    ],
  },
  primary: {
    d: "Signal Violet, immutable: the brand's highest-emphasis chromatic signal (Figma, Color Specification). Aliased only by color.mark.node.",
    name: "Signal Violet",
    oklch: [
      0.709587963,
      0.176901996,
      298.81,
    ],
  },
  secondary: {
    d: "Flux Blue, immutable: the supporting chromatic flow of structure and connection. Aliased only by color.border.structure.",
    name: "Flux Blue",
    oklch: [
      0.619587963,
      0.072021312,
      273.81,
    ],
  },
  void: {
    d: "Void Black, immutable: the dark endpoint of the neutrals, and the ground of brand moments. Aliased only by the Brand context.",
    name: "Void Black",
    oklch: [
      0.1015,
      0.0087,
      273.81,
    ],
  },
};
const neutralSteps = [
  13,
  16,
  19,
  20,
  24,
  30,
  38,
  41,
  52,
  60,
  63,
  70,
  77,
  84,
  86,
  90,
  91,
  93,
  95,
  96,
  99,
];
const chromatic = {
  27: {
    42: 0.09,
    47: 0.1,
    84: 0.05,
  },
  80: {
    45: 0.06,
    84: 0.05,
  },
  150: {
    45: 0.07,
    84: 0.065,
  },
  274: {
    72: 0.05,
  },
};
const hueExact = {
  27: 27,
  80: 80,
  150: 150,
  274: 273.81,
};

const prim = {};
for (const [k, v] of Object.entries(brand))
  prim[`primitive.brand.${k}`] = v.oklch;
for (const s of neutralSteps)
  prim[`primitive.neutral.${s}`] = neutral(s / 100, rule);
for (const [h, ls] of Object.entries(chromatic))
  for (const [l, c] of Object.entries(ls))
    prim[`primitive.chromatic.${h}.${l}`] = [
      Number(l) / 100,
      c,
      hueExact[h],
    ];
for (const [k, v] of Object.entries(prim))
  if (!inGamut(...v)) throw new Error(`${k} outside sRGB: ${v}`);

const P = raised === "paper" ? "primitive.brand.paper" : "primitive.neutral.99";
const roles = {
  "color.action.destructive.pressed": [
    "The only destructive fill: while pressed, or inside its confirmation; at rest a destructive action is ink with an error edge and icon.",
    "primitive.chromatic.27.42",
    "primitive.chromatic.27.84",
  ],
  "color.action.primary.$root": [
    "The fill of the primary action: ink.",
    "primitive.neutral.20",
    "primitive.neutral.95",
  ],
  "color.action.primary.hover": [
    "The fill of the primary action while hovered.",
    "primitive.neutral.30",
    "primitive.neutral.90",
  ],
  "color.action.primary.pressed": [
    "The fill of the primary action while pressed.",
    "primitive.neutral.13",
    "primitive.neutral.86",
  ],
  "color.border.control.$root": [
    "The neutral edge of a control, a list row or a table rule at rest.",
    "primitive.neutral.60",
    "primitive.neutral.70",
  ],
  "color.border.control.hover": [
    "The edge of a control while it is hovered or pressed.",
    "primitive.neutral.20",
    "primitive.neutral.95",
  ],
  "color.border.structure": [
    "Evidence structure only: section rules, chart grids and axes, the frame of a cover.",
    "primitive.brand.secondary",
    "primitive.chromatic.274.72",
  ],
  "color.data.series.1": [
    "The first data series; each series has its direct label, its shape and a paper gap from its neighbours.",
    "primitive.neutral.30",
    "primitive.neutral.91",
  ],
  "color.data.series.2": [
    "The second data series.",
    "primitive.neutral.41",
    "primitive.neutral.84",
  ],
  "color.data.series.3": [
    "The third data series.",
    "primitive.neutral.52",
    "primitive.neutral.77",
  ],
  "color.data.series.4": [
    "The fourth data series; past four, small multiples or one series against the rest.",
    "primitive.neutral.63",
    "primitive.neutral.70",
  ],
  "color.focus.ring": [
    "The focus indicator: a ring of ink, never violet.",
    "primitive.neutral.20",
    "primitive.neutral.95",
  ],
  "color.mark.node": [
    "The one node: the result, the selection or the origin; one meaning per view.",
    "primitive.brand.primary",
    "primitive.brand.primary",
  ],
  "color.mark.ring": [
    "The ring that holds the node: ink on paper, the ground itself on dark.",
    "primitive.neutral.20",
    "primitive.neutral.19",
  ],
  "color.state.error": [
    "Error ink: its icon, its word and its edge.",
    "primitive.chromatic.27.47",
    "primitive.chromatic.27.84",
  ],
  "color.state.info": [
    "Information is ink: its icon and its word.",
    "primitive.neutral.20",
    "primitive.neutral.95",
  ],
  "color.state.success": [
    "Success ink: its icon and its word.",
    "primitive.chromatic.150.45",
    "primitive.chromatic.150.84",
  ],
  "color.state.warning": [
    "Warning ink: its icon and its word.",
    "primitive.chromatic.80.45",
    "primitive.chromatic.80.84",
  ],
  "color.surface.page": [
    "The reading surface: under all body text, data and charts.",
    "primitive.neutral.96",
    "primitive.neutral.19",
  ],
  "color.surface.pressed": [
    "A control or a row while it is pressed.",
    "primitive.neutral.93",
    "primitive.neutral.16",
  ],
  "color.surface.raised": [
    "The faces of controls, hovered and selected rows, the plate of a figure: lighter than the page in light, higher in dark; never under body text.",
    P,
    "primitive.neutral.24",
  ],
  "color.text.disabled": [
    "Disabled labels: legible, as ARC Gold asks; the dashed edge, the missing fill and the word carry the state.",
    "primitive.neutral.38",
    "primitive.neutral.86",
  ],
  "color.text.display": [
    "Ink for text larger than 36 px, held at or under Lc 90.",
    "primitive.neutral.38",
    "primitive.neutral.86",
  ],
  "color.text.inverse": [
    "Labels on an ink fill or on a state fill.",
    P,
    "primitive.neutral.19",
  ],
  "color.text.primary": [
    "Ink: body, data, labels and the result.",
    "primitive.neutral.20",
    "primitive.neutral.95",
  ],
  "color.text.secondary": [
    "Secondary ink: axis titles, table heads, ticks, kickers; 16 px at weight 500 or larger.",
    "primitive.neutral.38",
    "primitive.neutral.86",
  ],
};
const brandContext = {
  "color.mark.ring": [
    "In the Brand context the ground itself holds the node.",
    "primitive.brand.void",
  ],
  "color.surface.page": [
    "In the Brand context the page is Void Black, the ground of the artwork.",
    "primitive.brand.void",
  ],
};

const set = (obj, path, leaf) => {
  const ks = path.split(".");
  let o = obj;
  ks.slice(0, -1).forEach((k) => {
    o = o[k] ??= {};
  });
  o[ks.at(-1)] = leaf;
};
const color = (v, d) => ({
  $description: d,
  $value: {
    colorSpace: "oklch",
    components: v,
  },
});
const alias = (ref, d) => ({
  $description: d,
  $value: `{${ref}}`,
});

const primDoc = {
  $schema: "https://www.designtokens.org/schemas/2025.10/format.json",
  primitive: {
    $description:
      "Primitive values: no product reads them; semantic tokens alias them.",
    $type: "color",
  },
};
for (const [k, v] of Object.entries(prim)) {
  const [, group, ...rest] = k.split(".");
  let d;
  if (group === "brand") d = brand[rest[0]].d;
  else if (group === "neutral")
    d = `Neutral at L ${v[0]}, on the ramp from Void Black to Paper White: H = 273.81 + 41 × (L − 0.1015) / 0.8919; C ${rule === "tent" ? "rises from 0.0087 at Void Black to 0.019 at L 0.40, then falls to 0.00448 at Paper White" : "runs straight from 0.0087 at Void Black to 0.00448 at Paper White"}.`;
  else
    d = `Chromatic step at H ${v[2]}, L ${v[0]}, C ${v[1]}: ${((v[1] / cmax(v[0], v[2])) * 100).toFixed(0)}% of the sRGB maximum chroma at its L and H, under Signal Violet's 100%.`;
  set(primDoc, k, color(v, d));
}
const themeDoc = (i) => {
  const doc = {
    $schema: "https://www.designtokens.org/schemas/2025.10/format.json",
    color: {
      $type: "color",
    },
  };
  for (const [k, r] of Object.entries(roles)) set(doc, k, alias(r[i], r[0]));
  return doc;
};
const ctxDoc = {
  $schema: "https://www.designtokens.org/schemas/2025.10/format.json",
  color: {
    $type: "color",
  },
};
for (const [k, r] of Object.entries(brandContext))
  set(ctxDoc, k, alias(r[1], r[0]));
const resolver = {
  $schema: "https://www.designtokens.org/schemas/2025.10/resolver.json",
  description:
    "The colour tokens of Armorer: the primitives, then the appearance, then the context of the view.",
  modifiers: {
    context: {
      contexts: {
        brand: [
          {
            $ref: "theme/dark.tokens.json",
          },
          {
            $ref: "context/brand.tokens.json",
          },
        ],
        evidence: [],
        product: [],
      },
      default: "evidence",
      description:
        "The context of the view, by the dials of Visual Alignment: Brand is dark on Void Black in both appearances.",
    },
    theme: {
      contexts: {
        dark: [
          {
            $ref: "theme/dark.tokens.json",
          },
        ],
        light: [
          {
            $ref: "theme/light.tokens.json",
          },
        ],
      },
      default: "light",
      description:
        "The appearance the reader chose, or the one of the system by default.",
    },
  },
  name: "Armorer colour",
  resolutionOrder: [
    {
      $ref: "#/sets/primitive",
    },
    {
      $ref: "#/modifiers/theme",
    },
    {
      $ref: "#/modifiers/context",
    },
  ],
  sets: {
    primitive: {
      description:
        "The brand colours, the neutral ramp and the chromatic steps.",
      sources: [
        {
          $ref: "primitive.tokens.json",
        },
      ],
    },
  },
  version: "2025.10",
};
const json = (o) => JSON.stringify(o, null, 2) + "\n";
writeFileSync(out + "tokens/primitive.tokens.json", json(primDoc));
writeFileSync(out + "tokens/theme/light.tokens.json", json(themeDoc(1)));
writeFileSync(out + "tokens/theme/dark.tokens.json", json(themeDoc(2)));
writeFileSync(out + "tokens/context/brand.tokens.json", json(ctxDoc));
writeFileSync(out + "tokens/armorer.resolver.json", json(resolver));

const resolve = (theme, context) => {
  const m = {};
  for (const [k, r] of Object.entries(roles))
    m[k] = r[theme === "light" && context !== "brand" ? 1 : 2];
  if (context === "brand")
    for (const [k, r] of Object.entries(brandContext)) m[k] = r[1];
  return Object.fromEntries(
    Object.entries(m).map(([k, ref]) => {
      const v = prim[ref];
      return [
        k.replace(".$root", ""),
        {
          hex: hexOf(...v),
          oklch: v,
          ref,
        },
      ];
    }),
  );
};
const views = {
  brand: resolve("light", "brand"),
  dark: resolve("dark", "evidence"),
  light: resolve("light", "evidence"),
};
const same =
  JSON.stringify(resolve("dark", "brand")) === JSON.stringify(views.brand) &&
  JSON.stringify(resolve("light", "product")) === JSON.stringify(views.light);
if (!same) throw new Error("permutations differ from the three views");

const cssName = (k) => "--" + k.replaceAll(".", "-");
const block = (sel, m) =>
  `${sel} {\n${Object.entries(m)
    .map(([k, e]) => `  ${cssName(k)}: ${e.hex};`)
    .join("\n")}\n}\n`;
writeFileSync(
  out + "armorer.css",
  block(':root, [data-theme="light"]', views.light) +
    block('[data-theme="dark"]', views.dark) +
    `@media (prefers-color-scheme: dark) {\n${block(':root:not([data-theme="light"])', views.dark).replace(/^/gm, "  ").trimEnd()}\n}\n` +
    block('[data-context="brand"]', views.brand),
);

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
const compat = (sel, m) =>
  `${sel} {\n${Object.entries(old)
    .map(([o, n]) => `  --${o}: ${m["color." + n].hex};`)
    .join(
      "\n",
    )}\n  --surface-void: ${views.brand["color.surface.page"].hex};\n${[
    1,
    2,
    3,
    4,
  ]
    .map((i) => `  --data-series-${i}: ${m["color.data.series." + i].hex};`)
    .join("\n")}\n}\n`;
writeFileSync(
  out + "compat.css",
  compat(".t-light", views.light) +
    compat(".t-dark", views.dark) +
    compat(".t-brand", views.brand),
);

const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
const lc = (f, b) => Number(APCAcontrast(sRGBtoY(rgb(f)), sRGBtoY(rgb(b))));
const pairs = JSON.parse(
  readFileSync(new URL("pairs.json", import.meta.url), "utf8"),
);
const rows = [];
let fail = 0;
for (const p of pairs)
  for (const view of p.views ?? [
    "light",
    "dark",
    "brand",
  ]) {
    const m = views[view],
      fg = m["color." + p.fg],
      bg = m["color." + p.bg];
    if (!fg || !bg) throw new Error(`no role in ${view}: ${p.fg} or ${p.bg}`);
    const v = lc(fg.hex, bg.hex),
      a = Math.abs(v);
    const px = (w) => Number(fontLookupAPCA(a)[w / 100]);
    let ok, need;
    if (p.use === "body") {
      need = "body: Lc ≥ 90 at 16 px 400";
      ok = a >= 90;
    } else if (p.use === "text") {
      need = `lookup: ${px(p.weight)} px at ${p.weight}`;
      ok = px(p.weight) < 400 && p.size >= px(p.weight) && a >= 45;
    } else if (p.use === "large") {
      need = `> 36 px: Lc ≤ 90, lookup ${px(p.weight)} px at ${p.weight}`;
      ok = a <= 90 && px(p.weight) < 400 && p.size >= px(p.weight);
    } else if (p.use === "nontext") {
      need = "Lc ≥ 45 against the adjacent colour";
      ok = a >= 45;
    } else throw new Error("unknown use " + p.use);
    if (!ok) fail++;
    rows.push({
      bg: p.bg,
      bgHex: bg.hex,
      fg: p.fg,
      fgHex: fg.hex,
      lc: Math.round(v * 10) / 10,
      min400: px(400),
      min500: px(500),
      min600: px(600),
      name: p.name,
      need,
      ok,
      size: p.size,
      use: p.use,
      view,
      weight: p.weight,
    });
  }
writeFileSync(out + "matrix.json", json(rows));
writeFileSync(out + "views.json", json(views));
console.log(
  `${rule}-${raised}: ${Object.keys(prim).length} primitives, ${Object.keys(roles).length} roles, ${rows.length} pairs, ${fail} failing`,
);
for (const r of rows.filter((r) => !r.ok))
  console.log("FAIL", r.view, r.name, r.fgHex, r.bgHex, r.lc, r.need);
