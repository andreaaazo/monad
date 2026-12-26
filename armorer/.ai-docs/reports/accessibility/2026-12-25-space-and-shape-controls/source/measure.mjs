// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync, spawn } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const HERE = import.meta.dirname;
const ARMORER = path.resolve(HERE, "../../../../..");
const LONGEST = 120_000;
const PRINTS = [
  "normal@1",
  "normal@1.5",
  "normal@2",
  "forced@1",
  "text200@1",
  "reduced@1",
];
const THEMES = [
  "light",
  "dark",
];
const [, , configPath, out, ...options] = process.argv;
if (!configPath || !out) {
  console.error(
    "usage: node measure.mjs <config.json> <folder> [solution=a,b] [page=x] [theme=light] [print=normal@1,forced@1] [root=<folder the pages start from>] [jobs=2]",
  );
  process.exit(2);
}
const only = Object.fromEntries(
  options.map((option) => {
    const at = option.indexOf("=");
    return [
      option.slice(0, at),
      option.slice(at + 1).split(","),
    ];
  }),
);
const config = JSON.parse(fs.readFileSync(configPath, "utf8"));
const chosen = (name, all) => {
  const given = only[name] ?? all;
  const wrong = given.filter((one) => !all.includes(one));
  if (wrong.length) {
    console.error(`measure: no ${name} ${wrong.join(", ")}`);
    process.exit(2);
  }
  return given;
};
const root = path.resolve(only.root?.[0] ?? path.dirname(configPath));
fs.mkdirSync(out, {
  recursive: true,
});
const lc = path.resolve(out, "lc");
execFileSync(
  "mise",
  [
    "exec",
    "--",
    "go",
    "build",
    "-o",
    lc,
    path.join(HERE, "lc/main.go"),
  ],
  {
    cwd: ARMORER,
    stdio: "inherit",
  },
);
const browser = execFileSync(
  "mise",
  [
    "which",
    "chrome-headless-shell",
  ],
  {
    cwd: ARMORER,
    encoding: "utf8",
  },
).trim();
const run = (program, given) =>
  new Promise((done) => {
    const child = spawn(program, given, {
      env: {
        ...process.env,
        ARMORER_LC: lc,
      },
      stdio: "inherit",
      timeout: LONGEST,
    });
    child.once("exit", (code) => done(code === 0));
  });
const jobs = [];
for (const page of config.pages)
  for (const solution of Object.keys(config.solutions))
    for (const theme of page.themes ?? THEMES)
      for (const print of page.prints ?? PRINTS)
        jobs.push({
          page: page.name,
          print,
          solution,
          theme,
        });
const wanted = {
  page: chosen(
    "page",
    config.pages.map(({ name }) => name),
  ),
  print: chosen("print", PRINTS),
  solution: chosen("solution", Object.keys(config.solutions)),
  theme: chosen("theme", THEMES),
};
const queue = jobs.filter((job) =>
  Object.entries(wanted).every(([name, all]) => all.includes(job[name])),
);
if (!queue.length) {
  console.error("measure: nothing to measure");
  process.exit(2);
}
let failed = 0;
const work = async () => {
  for (let job = queue.shift(); job; job = queue.shift()) {
    const facts = path.join(
      out,
      "raw",
      job.solution,
      job.page,
      `${job.theme}-${job.print}`,
      "facts.json",
    );
    const good =
      (await run("node", [
        path.join(HERE, "capture.mjs"),
        browser,
        configPath,
        root,
        out,
        job.solution,
        job.page,
        job.theme,
        job.print,
      ])) &&
      (await run("python3", [
        path.join(HERE, "judge.py"),
        out,
        facts,
      ]));
    if (!good) {
      failed += 1;
      console.error(`measure: failed ${Object.values(job).join(" ")}`);
    }
  }
};
await Promise.all(
  Array.from(
    {
      length: Number(only.jobs?.[0] ?? 2),
    },
    work,
  ),
);
if (
  !(await run("python3", [
    path.join(HERE, "gather.py"),
    out,
  ]))
)
  failed += 1;
process.exit(failed ? 1 : 0);
