// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";
import { neutral } from "../src/rule.mjs";

const rd = (p) => JSON.parse(readFileSync(p, "utf8")),
  wr = (p, o) => writeFileSync(p, JSON.stringify(o, null, 2) + "\n");
const prim = rd("tokens/primitive.tokens.json");
const N = prim.primitive.neutral;
const desc = (L) =>
  `Neutral at L ${L}, on the ramp from Void Black to Paper White: H = 273.81 + 41 × (L − 0.1015) / 0.8919; C rises from 0.0087 at Void Black to 0.019 at L 0.40, then falls to 0.00448 at Paper White.`;
for (const s of [
  "13",
  "63",
  "84",
  "91",
])
  delete N[s];
for (const s of [
  50,
  58,
  66,
  76,
  81,
])
  N[String(s)] = {
    $description: desc(s / 100),
    $value: {
      colorSpace: "oklch",
      components: neutral(s / 100),
    },
  };
prim.primitive.neutral = Object.fromEntries(
  Object.entries(N).sort((a, b) => Number(a[0]) - Number(b[0])),
);
wr("tokens/primitive.tokens.json", prim);
const a = (ref, d) => ({
  $description: d,
  $value: `{primitive.${ref}}`,
});
for (const [theme, v] of [
  [
    "light",
    0,
  ],
  [
    "dark",
    1,
  ],
]) {
  const p = `tokens/theme/${theme}.tokens.json`,
    doc = rd(p),
    c = doc.color;
  const pick = (l, d) => (v ? d : l);
  c.surface.raised.$description =
    "The faces of controls, hovered rows, and selected rows with their mark (the node for the one current choice, a check in ink for each of several), and the plate of a figure: lighter than the page in light, higher in dark; never under body text.";
  c.surface.highlight = a(
    pick("neutral.20", "neutral.95"),
    "Highlighted text, as when the reader selects it to copy: set in reverse, its text in color.text.inverse.",
  );
  c.text.primary.$description =
    "Ink: body, data, labels and the result, up to 36 px; above 36 px, color.text.display.";
  c.text.secondary.$description =
    "Secondary ink: axis titles, table heads, ticks, kickers; at weight 500 or heavier.";
  c.text.display = a(
    pick("neutral.38", "neutral.90"),
    "Ink for text larger than 36 px, held at or under Lc 90.",
  );
  c.text.disabled = a(
    pick("neutral.52", "neutral.77"),
    "Disabled labels: non-fluent text by ARC Gold (its lookup less Lc 20, never under 30); a disabled control also keeps its dashed edge and loses its fill.",
  );
  c.text.placeholder = a(
    pick("neutral.52", "neutral.77"),
    "Placeholder text in an empty field: non-fluent text by ARC Gold; never the only label of its field.",
  );
  c.text = {
    disabled: c.text.disabled,
    display: c.text.display,
    inverse: c.text.inverse,
    placeholder: c.text.placeholder,
    primary: c.text.primary,
    secondary: c.text.secondary,
  };
  c.border.control = {
    $root: c.border.control.$root,
    hover: a(
      pick("neutral.20", "neutral.95"),
      "The edge of a control while it is hovered.",
    ),
    pressed: a(
      pick("neutral.20", "neutral.95"),
      "The edge of a control while it is pressed.",
    ),
  };
  c.focus.ring.$description =
    "The focus indicator: a ring of ink outside the control, with a gap of the surface between ring and control; measured against that surface, never against the fill of the control; never violet.";
  c.action.primary.pressed = a(
    pick("neutral.38", "neutral.86"),
    "The fill of the primary action while pressed: one step further toward the page than hover.",
  );
  c.action.primary.hover.$description =
    "The fill of the primary action while hovered: one step toward the page.";
  const s = v
    ? [
        "neutral.70",
        "neutral.76",
        "neutral.81",
        "neutral.86",
      ]
    : [
        "neutral.41",
        "neutral.50",
        "neutral.58",
        "neutral.66",
      ];
  c.data.series = {
    1: a(
      s[0],
      "A single series, or the first: at the weight of the route, quieter than the ink of the result. Each series has its direct label, its marker and a gap of the page from its neighbours.",
    ),
    2: a(s[1], "The second data series."),
    3: a(s[2], "The third data series."),
    4: a(
      s[3],
      "The fourth data series; past four, small multiples, or one series against the rest.",
    ),
  };
  doc.color = {
    $type: "color",
    action: c.action,
    border: c.border,
    data: c.data,
    focus: c.focus,
    mark: c.mark,
    state: c.state,
    surface: {
      highlight: c.surface.highlight,
      page: c.surface.page,
      pressed: c.surface.pressed,
      raised: c.surface.raised,
    },
    text: c.text,
  };
  wr(p, doc);
}
