// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";

const base = new URL("..", import.meta.url).pathname.replace(/\/$/, "");
fs.mkdirSync(`${base}/forced`, {
  recursive: true,
});
const shot = (page, dark, w, h) =>
  new Promise((done) => {
    const name = `${page}-${dark ? "dark" : "light"}`;
    spawn(
      "/snap/bin/chromium",
      [
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        "--no-first-run",
        "--allow-file-access-from-files",
        "--force-high-contrast",
        ...(dark
          ? [
              "--force-dark-mode",
            ]
          : []),
        `--user-data-dir=${base}/profile-forced-${name}`,
        `--window-size=${w},${h}`,
        "--virtual-time-budget=3000",
        `--screenshot=${base}/forced/${name}.png`,
        `file://${base}/out/${page}.html`,
      ],
      {
        stdio: "ignore",
        timeout: 40000,
      },
    ).on("exit", done);
  });
await Promise.all(
  [
    [
      "cases",
      1440,
      1900,
    ],
    [
      "trend",
      1440,
      1200,
    ],
    [
      "table",
      1440,
      1100,
    ],
  ].flatMap(([p, w, h]) => [
    shot(p, false, w, h),
    shot(p, true, w, h),
  ]),
);
