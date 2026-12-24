// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";

const base = process.cwd();
fs.mkdirSync("fc", {
  recursive: true,
});
const c = (n, p, w, h) =>
  new Promise((r) => {
    const x = spawn(
      "/snap/bin/chromium",
      [
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        "--no-first-run",
        "--allow-file-access-from-files",
        "--force-high-contrast",
        `--user-data-dir=${base}/profile-fc-${n}`,
        `--window-size=${w},${h}`,
        "--virtual-time-budget=2000",
        `--screenshot=${base}/fc/${n}.png`,
        `file://${base}/out/${p}`,
      ],
      {
        stdio: "ignore",
        timeout: 40000,
      },
    );
    x.on("exit", r);
  });
await Promise.all([
  c("cases", "cases.html", 1440, 1500),
  c("table", "table.html", 1440, 1100),
]);
