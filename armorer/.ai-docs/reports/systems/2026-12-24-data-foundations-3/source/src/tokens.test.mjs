// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import assert from "node:assert/strict";
import fs from "node:fs";
import { test } from "node:test";
import { files, medium, resolved } from "./tokens.mjs";

const PAGE = [
  "data.group.gap",
  "data.plot.height",
  "data.row.height",
  "data.step.thickness",
];
const RUN = [
  "data.run.gap",
  "data.run.thickness",
  "data.run-small.gap",
  "data.run-small.thickness",
  "data.scale.thickness",
];
const nodes = (name) =>
  files(name).map((f) =>
    JSON.parse(
      fs.readFileSync(new URL(`tokens/${f}`, import.meta.url), "utf8"),
    ),
  );
test("each medium has the measures of a run", () => {
  for (const m of [
    "wide",
    "narrow",
    "sheet",
    "slide",
    "cover",
  ])
    for (const k of RUN) assert.ok(medium(m)[k].value > 0, `${m} ${k}`);
});
test("a slide and a cover are refused the measures of a page", () => {
  for (const m of [
    "slide",
    "cover",
  ])
    for (const k of PAGE)
      assert.throws(
        () => medium(m)[k],
        new RegExp(`${k} has no value on a ${m}`),
      );
  for (const m of [
    "wide",
    "narrow",
    "sheet",
  ])
    for (const k of PAGE) assert.ok(medium(m)[k].value > 0);
});
test("a medium spelt wrong is refused by name", () => {
  const [data, ...rest] = nodes("wide");
  data.data.group.gap.$extensions["io.github.andreaaazo.armorer"].media[0] =
    "wiide";
  assert.throws(
    () =>
      resolved("wide", [
        data,
        ...rest,
      ]),
    /data\.group\.gap names a medium, wiide/,
  );
});
test("a value of a medium that forgets its list is refused", () => {
  const all = nodes("sheet");
  delete all[2].data.plot.height.$extensions;
  assert.throws(
    () => resolved("sheet", all),
    /data\.plot\.height names two lists/,
  );
});
test("the sheet has the node of the composition", () => {
  const theirs = JSON.parse(
      fs.readFileSync(
        new URL(
          "../canvas/tokens/medium/sheet.layout.tokens.json",
          import.meta.url,
        ),
        "utf8",
      ),
    ).mark,
    mine = medium("sheet");
  for (const k of [
    "node",
    "ring",
  ])
    assert.equal(mine[`mark.${k}`].value, theirs[k].$value.value);
});
