// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { readFileSync, writeFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";
import { hexOf, inGamut, neutral } from "../src/rule.mjs";

const dir = process.argv[2];
const base = JSON.parse(
  readFileSync(new URL("../out/views.json", import.meta.url), "utf8"),
);
const read = (p) => JSON.parse(readFileSync(`${dir}/${p}`, "utf8"));
const write = (p, o) =>
  writeFileSync(`${dir}/${p}`, JSON.stringify(o, null, 2) + "\n");
const prim = read("tokens/primitive.tokens.json");
const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
const lc = (f, b) =>
  Number(APCAcontrast(sRGBtoY(rgb(hexOf(...f))), sRGBtoY(rgb(hexOf(...b)))));
const grid = [
  ...Array(89).keys(),
].map((i) => (i + 11) / 100);
const r2 = (x) => Math.round(x * 100) / 100;
const N = (L) => neutral(L);
const chroma = (h, c, hue) => (L) => [
  L,
  c,
  hue,
];

const INTENTS = [
  "ink (text.primary, action.primary, focus.ring, border.control hover and pressed, state.info, surface.highlight, and mark.ring in light): the nearest step at or above |Lc| 95 on the page",
  "text.secondary and text.display: the nearest step at or above |Lc| of ink minus 10",
  "text.disabled and text.placeholder: the nearest step at or above |Lc| 60",
  "border.control: the nearest step at or above |Lc| 50",
  "action.primary hover and pressed: rest moved 0.10 and 0.18 of L toward the page, less where text.inverse would fall under |Lc| 75",
  "state error, warning and success: same H and C as signed, the nearest L at or above |Lc| 75",
  "data.series.1 to .4: the nearest steps at or above |Lc| 80, 70, 60, 50; the single series as series.1",
  "border.structure in dark: same H and C as signed, the nearest L at or above |Lc| 50",
  "mark.ring in dark: left as signed, an authored exception (the ground itself holds the node), neither solved nor counted",
  "action.destructive.pressed: same H and C as signed, the L nearest the page under which text.inverse holds |Lc| 75",
  "text.inverse: the paper-side extreme of the three surfaces; hover and pressed shrink their shift until text.inverse holds |Lc| 75 on them (a joint constraint)",
];

const nearestAbove = (family, ground, target, holdsAll = () => true) => {
  const sideOk = (L) => Math.sign(L - ground[0]) !== 0;
  let best = null;
  for (const L of grid) {
    const c = family(L);
    if (!inGamut(...c) || !sideOk(L)) continue;
    const a = Math.abs(lc(c, ground));
    if (a + 1e-9 < target || !holdsAll(c)) continue;
    if (best === null || a < best.a)
      best = {
        a,
        L,
      };
  }
  return best.L;
};
const towardInk = (ground, ink) => (L) =>
  Math.sign(L - ground[0]) === Math.sign(ink - ground[0]);

const { rules } = JSON.parse(
  readFileSync(new URL("../tokens/contrast.json", import.meta.url), "utf8"),
);
const px = (a, w) => Number(fontLookupAPCA(a)[w / 100]);
const passes = (r, f, b) => {
  const a = Math.abs(lc(f, b));
  if (r.use === "body") return a >= 75 && px(a, r.weight) <= r.size;
  if (r.use === "text") return a >= 45 && px(a, r.weight) <= r.size;
  if (r.use === "large") return a <= 90 && px(a, r.weight) <= r.size;
  if (r.use === "spot") return a >= 30 && px(a + 20, r.weight) <= r.size;
  return a >= 45;
};
const surfaces = [
  "color.surface.page",
  "color.surface.raised",
  "color.surface.pressed",
];
const onSurfaces = (role, view, V) => (c) =>
  rules
    .filter(
      (r) =>
        r.fg === role &&
        (
          r.views ?? [
            "light",
            "dark",
          ]
        ).includes(view),
    )
    .every((r) =>
      r.on
        .filter((g) => surfaces.includes(g))
        .every((g) => passes(r, c, V[g].oklch)),
    );

const result = {};
for (const view of [
  "light",
  "dark",
]) {
  const V = base[view],
    page = V["color.surface.page"].oklch;
  const inkSide = view === "light" ? -1 : 1;
  const onInkSide = (f) => (L) =>
    Math.sign(L - page[0]) === inkSide
      ? f(L)
      : [
          L,
          9,
          0,
        ];
  const pick = {};
  const ink = nearestAbove(onInkSide(N), page, 95);
  const inkLc = Math.abs(lc(N(ink), page));
  for (const k of [
    "color.text.primary",
    "color.action.primary",
    "color.focus.ring",
    "color.border.control.hover",
    "color.border.control.pressed",
    "color.state.info",
    "color.surface.highlight",
  ])
    pick[k] = [
      "neutral",
      ink,
    ];
  if (view === "light")
    pick["color.mark.ring"] = [
      "neutral",
      ink,
    ];
  const sec = nearestAbove(
    onInkSide(N),
    page,
    inkLc - 10,
    onSurfaces("color.text.secondary", view, V),
  );
  pick["color.text.secondary"] = [
    "neutral",
    sec,
  ];
  pick["color.text.display"] = [
    "neutral",
    sec,
  ];
  const dis = nearestAbove(
    onInkSide(N),
    page,
    60,
    (c) =>
      onSurfaces("color.text.disabled", view, V)(c) &&
      onSurfaces("color.text.placeholder", view, V)(c),
  );
  pick["color.text.disabled"] = [
    "neutral",
    dis,
  ];
  pick["color.text.placeholder"] = [
    "neutral",
    dis,
  ];
  pick["color.border.control"] = [
    "neutral",
    nearestAbove(
      onInkSide(N),
      page,
      50,
      onSurfaces("color.border.control", view, V),
    ),
  ];
  const dir1 = -inkSide;
  const surf = [
    "color.surface.page",
    "color.surface.raised",
    "color.surface.pressed",
  ].map((k) => V[k].oklch[0]);
  const inv = view === "light" ? Math.max(...surf) : Math.min(...surf);
  pick["color.text.inverse"] = [
    "neutral",
    inv,
  ];
  const holds = (L) => Math.abs(lc(N(inv), N(L))) >= 75;
  const shift = (d) => {
    let x = d;
    while (x > 0 && !holds(r2(ink + dir1 * x))) x = r2(x - 0.01);
    return r2(ink + dir1 * x);
  };
  pick["color.action.primary.hover"] = [
    "neutral",
    shift(0.1),
  ];
  pick["color.action.primary.pressed"] = [
    "neutral",
    shift(0.18),
  ];
  for (const [k, ref] of [
    [
      "color.state.error",
      null,
    ],
    [
      "color.state.warning",
      null,
    ],
    [
      "color.state.success",
      null,
    ],
  ]) {
    const [, , h, l] = V[k].ref.split("."),
      [, C, H] = prim.primitive.chromatic[h][l].$value.components;
    pick[k] = [
      "chromatic",
      nearestAbove(
        onInkSide(chroma(h, C, H)),
        page,
        75,
        onSurfaces(k, view, V),
      ),
      h,
      C,
      H,
    ];
  }
  const series = [
    80,
    70,
    60,
    50,
  ].map((t) =>
    nearestAbove(
      onInkSide(N),
      page,
      t,
      onSurfaces("color.data.series.1", view, V),
    ),
  );
  series.forEach((L, i) => {
    pick[`color.data.series.${i + 1}`] = [
      "neutral",
      L,
    ];
  });
  pick["color.data.series"] = [
    "neutral",
    series[0],
  ];
  if (view === "dark") {
    const [, , h, l] = V["color.border.structure"].ref.split("."),
      [, C, H] = prim.primitive.chromatic[h][l].$value.components;
    pick["color.border.structure"] = [
      "chromatic",
      nearestAbove(
        onInkSide(chroma(h, C, H)),
        page,
        50,
        onSurfaces("color.border.structure", view, V),
      ),
      h,
      C,
      H,
    ];
  }
  const [, , dh, dl] = V["color.action.destructive.pressed"].ref.split("."),
    [, dC, dH] = prim.primitive.chromatic[dh][dl].$value.components;
  const destr = grid
    .filter(
      (L) =>
        Math.sign(L - page[0]) === inkSide &&
        inGamut(L, dC, dH) &&
        Math.abs(
          lc(N(inv), [
            L,
            dC,
            dH,
          ]),
        ) >= 75,
    )
    .sort((a, b) => Math.abs(a - page[0]) - Math.abs(b - page[0]))[0];
  pick["color.action.destructive.pressed"] = [
    "chromatic",
    destr,
    dh,
    dC,
    dH,
  ];
  result[view] = pick;
}

const key = (L) => String(Math.round(L * 100));
const changes = [],
  moves = [];
let same = 0,
  total = 0;
for (const view of [
  "light",
  "dark",
]) {
  const file = `tokens/theme/${view}.tokens.json`,
    t = read(file);
  for (const [role, p] of Object.entries(result[view])) {
    let ref;
    if (p[0] === "neutral") {
      ref = `primitive.neutral.${key(p[1])}`;
      prim.primitive.neutral[key(p[1])] ??= {
        $description: "Solver step.",
        $value: {
          colorSpace: "oklch",
          components: N(p[1]),
        },
      };
    } else {
      ref = `primitive.chromatic.${p[2]}.${key(p[1])}`;
      prim.primitive.chromatic[p[2]][key(p[1])] ??= {
        $description: "Solver step.",
        $value: {
          colorSpace: "oklch",
          components: [
            p[1],
            p[3],
            p[4],
          ],
        },
      };
    }
    let node = t.color;
    for (const k of role.split(".").slice(1)) node = node[k];
    const tok = node.$value !== undefined ? node : node.$root;
    total++;
    if (tok.$value === `{${ref}}`) same++;
    else {
      changes.push(`${view} ${role}: ${tok.$value} -> {${ref}}`);
      moves.push(Math.round(Math.abs(p[1] - base[view][role].oklch[0]) * 100));
    }
    tok.$value = `{${ref}}`;
  }
  write(file, t);
}
write("tokens/primitive.tokens.json", prim);
const lines = [
  "Intents:",
  ...INTENTS.map((s) => `- ${s}`),
  "",
  `${same} of ${total} solved pins equal the signed pins; ${changes.length} depart, by ΔL: ${[
    1,
    2,
    3,
    4,
    5,
  ]
    .map((k) => `${moves.filter((m) => m === k).length} by 0.0${k}`)
    .join(
      ", ",
    )}, ${moves.filter((m) => m > 5).length} by more (largest 0.${String(Math.max(...moves)).padStart(2, "0")})`,
  ...changes,
];
writeFileSync(`${dir}/work/solver.txt`, lines.join("\n") + "\n");
console.log(lines.join("\n"));
