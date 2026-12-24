// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { each, end, open } from "./lab.mjs";
import { load } from "./proto/resolve.mjs";

const { resolve } = load(process.argv[2]);
const wanted = (view) => {
  const out = {};
  for (const [name, { type, value }] of Object.entries(view)) {
    if (name.startsWith("primitive.")) continue;
    const p = `--${name.replaceAll(".", "-")}`;
    if (type === "color") out[p] = `oklch(${value.components.join(" ")})`;
    if (type === "dimension") out[p] = `${value.value}${value.unit}`;
    if (type === "transition") {
      out[`${p}-duration`] = `${value.duration.value}ms`;
      out[`${p}-delay`] = `${value.delay.value}ms`;
      out[`${p}-curve`] = `cubic-bezier(${value.timingFunction.join(", ")})`;
      out[p] =
        `${value.duration.value}ms cubic-bezier(${value.timingFunction.join(", ")}) ${value.delay.value}ms`;
    }
  }
  return out;
};
const cases = [];
for (const system of [
  "light",
  "dark",
])
  for (const theme of [
    undefined,
    "light",
    "dark",
  ])
    for (const context of [
      undefined,
      "evidence",
      "product",
      "brand",
    ])
      for (const motion of [
        "full",
        "reduced",
      ])
        for (const inside of [
          undefined,
          "evidence",
          "product",
          "brand",
        ]) {
          if (context === "brand" && inside) continue;
          cases.push({
            context,
            inside,
            motion,
            system,
            theme,
          });
        }
let faults = 0;
let values = 0;
const pages = {};
for (const system of [
  "light",
  "dark",
])
  for (const motion of [
    "full",
    "reduced",
  ])
    pages[system + motion] = await open({
      motion,
      page: "evidence",
      system,
    });
await each(
  cases,
  async ({ system, theme, context, motion, inside }) => {
    const page = pages[system + motion];
    const seen = resolve({
      context: inside ?? context ?? "evidence",
      motion,
      theme: theme ?? system,
    });
    const want = wanted(seen);
    const got = await page.evaluate(
      ([t, c, i, names]) => {
        const root = document.documentElement;
        if (t) root.dataset.theme = t;
        else delete root.dataset.theme;
        if (c) root.dataset.context = c;
        else delete root.dataset.context;
        const part = document.createElement("section");
        if (i) part.dataset.context = i;
        document.body.append(part);
        const style = getComputedStyle(i ? part : root);
        const out = Object.fromEntries(
          names.map((n) => [
            n,
            style.getPropertyValue(n).trim(),
          ]),
        );
        part.remove();
        return out;
      },
      [
        theme,
        context,
        inside,
        Object.keys(want),
      ],
    );
    for (const [name, value] of Object.entries(want)) {
      values++;
      if (got[name] !== value) {
        faults++;
        if (faults < 12)
          console.log(
            "FAULT",
            JSON.stringify({
              context,
              got: got[name],
              inside,
              motion,
              name,
              system,
              theme,
              value,
            }),
          );
      }
    }
  },
  1,
);
console.log(
  JSON.stringify({
    cases: cases.length,
    faults,
    values,
  }),
);
await end();
