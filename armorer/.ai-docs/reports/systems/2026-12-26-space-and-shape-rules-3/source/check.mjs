// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { execFile, execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const [, , what = "all", only = ""] = process.argv;
const here = import.meta.dirname;
const armorer = process.env.ARMORER ?? path.resolve(here, "../../../../..");
const drawings = path.resolve(process.env.DRAWINGS ?? here);
const out = fs.mkdtempSync(
  path.join(
    process.env.CLAUDE_JOB_DIR
      ? `${process.env.CLAUDE_JOB_DIR}/tmp`
      : os.tmpdir(),
    "check-",
  ),
);
const env = {
  ...process.env,
  ARMORER: armorer,
};
const python = process.env.PYTHON ?? "python3";
const lc = process.env.LC ?? path.join(out, "lc");
if (!process.env.LC)
  execFileSync(
    "mise",
    [
      "exec",
      "--",
      "go",
      "build",
      "-o",
      lc,
      path.join(here, "lc.go"),
    ],
    {
      cwd: armorer,
      stdio: "inherit",
    },
  );
const run = (program, args) =>
  new Promise((done) => {
    execFile(
      program,
      args,
      {
        cwd: drawings,
        env,
        maxBuffer: 1 << 26,
        timeout: 110_000,
      },
      (error, stdout, stderr) =>
        done({
          code: error ? (error.code ?? "stopped") : 0,
          text: stdout + stderr,
        }),
    );
  });
const node = (...args) => run("node", args);
const drawn = async (name, draw, judge) => {
  const folder = path.join(out, name);
  const first = await draw(folder);
  return first.code ? first : judge(folder);
};
const states = (theme, fault = "") =>
  drawn(
    `states-${theme}-${path.basename(fault)}`,
    (folder) => node("collect.mjs", folder, theme, fault),
    (folder) =>
      run(python, [
        "-B",
        "states.py",
        folder,
        lc,
        theme,
      ]),
  );
const layers = (fault = "") =>
  drawn(
    `layers-${path.basename(fault)}`,
    (folder) => node("layers.mjs", folder, fault),
    (folder) =>
      run(python, [
        "-B",
        "layers.py",
        folder,
        lc,
      ]),
  );
const audit = (views, fault = "") => node("audit.mjs", "after", fault, views);
const reach = (views, fault = "") => node("reach.mjs", ".", views, fault);
const whole = (views, fault = "") =>
  node("layers-whole.mjs", ".", views, fault);
const still = (views, fault = "") => node("still.mjs", ".", views, fault);
const kept = () =>
  run(python, [
    "-B",
    "kept.py",
    "..",
    path.join(armorer, "tokens/generated/armorer.css"),
    "proposed.css",
  ]);
const jobs = {
  all: [
    [
      "pinned.css",
      () => node("pin.mjs", "check"),
    ],
    [
      "audit, 1200 and 1440",
      () => audit("files-1440|files-1200"),
    ],
    [
      "audit, 320 and 390",
      () => audit("files-390|files-320"),
    ],
    [
      "audit, the other widths",
      () => audit("files-6|files-7|files-8|files-10|files-11|files-19"),
    ],
    [
      "audit, the other pages",
      () => audit("measures|settings|windows"),
    ],
    [
      "audit, every width",
      () => audit("sweep"),
    ],
    [
      "states, light",
      () => states("light"),
    ],
    [
      "states, dark",
      () => states("dark"),
    ],
    [
      "states, forced",
      () => states("forced"),
    ],
    [
      "layers",
      () => layers(),
    ],
    [
      "reach, menus and dialogs",
      () => reach("menu|long|choice|swap"),
    ],
    [
      "reach, panes and ways",
      () => reach("pane|add|dialog|list|ways|removes|alone"),
    ],
    [
      "layers-whole, dialogs",
      () => whole("choice|swap|dialog"),
    ],
    [
      "layers-whole, menus",
      () => whole("menu|long|pane|add"),
    ],
    [
      "still, the row under the finger",
      () => still(""),
    ],
    [
      "kept",
      kept,
    ],
  ],
  faults: () =>
    JSON.parse(fs.readFileSync(path.join(here, "faults.json"), "utf8")).map(
      ({ by, caught, file, views = "" }) => [
        file,
        () => {
          const fault = path.join(here, "faults", file);
          return {
            audit: () => audit(views, fault),
            dark: () => states("dark", fault),
            forced: () => states("forced", fault),
            layers: () => layers(fault),
            light: () => states("light", fault),
            reach: () => reach(views, fault),
            still: () => still(views, fault),
            whole: () => whole(views, fault),
          }[by]();
        },
        caught,
      ],
    ),
};
const list = (what === "faults" ? jobs.faults() : jobs.all).filter(
  ([name]) => !only || only.split("|").some((one) => name.startsWith(one)),
);
if (!list.length) throw new Error(`nothing is named by "${only}"`);
let wrong = 0;
const queue = [
  ...list,
];
await Promise.all(
  Array.from(
    {
      length: 2,
    },
    async () => {
      while (queue.length) {
        const [name, start, caught] = queue.shift();
        const { code, text } = await start();
        const lines = text.split("\n");
        const says = lines.find((line) =>
          /\d+ faults|is what after/.test(line),
        );
        const found = new Set(
          lines
            .slice(lines.indexOf(says) + 1)
            .map((line) => line.split(" ")[0])
            .filter((word) => /^[a-z0-9-]+$/.test(word)),
        );
        if (what === "faults") {
          const seen = says && found.has(caught);
          if (!seen) wrong += 1;
          console.log(
            `${seen ? "caught" : "NOT CAUGHT"} ${name}: ${caught}${
              seen
                ? ""
                : `; found ${
                    [
                      ...found,
                    ].join(", ") || lines.at(-2)
                  }`
            }`,
          );
          continue;
        }
        const passes = code === 0 && says && !/[1-9]\d* faults/.test(says);
        if (!passes) wrong += 1;
        console.log(
          `${name}: ${says ?? `stopped, ${code}`}${passes ? "" : `\n${lines.slice(-30).join("\n")}`}`,
        );
        const unseen = lines.find((line) => line.startsWith("not looked at"));
        if (unseen) console.log(`  ${unseen}`);
      }
    },
  ),
);
fs.rmSync(out, {
  recursive: true,
});
console.log(`${list.length} run, ${wrong} wrong`);
if (wrong) process.exitCode = 1;
