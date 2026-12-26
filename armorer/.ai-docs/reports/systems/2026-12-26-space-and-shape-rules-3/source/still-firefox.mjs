// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { spawn } from "node:child_process";
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { sleep } from "./shoot.mjs";

const SIZES = [
  [
    320,
    568,
  ],
  [
    390,
    844,
  ],
  [
    768,
    1024,
  ],
  [
    1440,
    900,
  ],
];
const text = Number(process.argv[2]);
const armorer = path.resolve(import.meta.dirname, "../../../../..");
const TYPES = {
  ".css": "text/css",
  ".html": "text/html",
  ".js": "text/javascript",
};
const server = http.createServer((ask, answer) => {
  const file = path.join(
    armorer,
    decodeURIComponent(new URL(ask.url, "http://localhost").pathname),
  );
  if (!file.startsWith(armorer) || !fs.existsSync(file)) {
    answer.writeHead(404).end();
    return;
  }
  answer.writeHead(200, {
    "content-type": TYPES[path.extname(file)] ?? "application/octet-stream",
  });
  fs.createReadStream(file).pipe(answer);
});
await new Promise((done) => server.listen(0, "127.0.0.1", done));
const port = 4500 + text;
const driver = spawn(
  "geckodriver",
  [
    "--port",
    String(port),
  ],
  {
    stdio: "ignore",
  },
);
const call = async (method, where, body) => {
  const { value } = await (
    await fetch(`http://127.0.0.1:${port}${where}`, {
      body: body && JSON.stringify(body),
      headers: {
        "content-type": "application/json",
      },
      method,
    })
  ).json();
  if (value?.error) throw new Error(value.message);
  return value;
};
for (let turn = 0; ; turn += 1)
  try {
    await call("GET", "/status");
    break;
  } catch (error) {
    if (turn > 150) throw error;
    await sleep(200);
  }
const { sessionId } = await call("POST", "/session", {
  capabilities: {
    alwaysMatch: {
      browserName: "firefox",
      "moz:firefoxOptions": {
        args: [
          "-headless",
          "--width=1500",
          "--height=1100",
        ],
        prefs: {
          "font.size.variable.x-western": text,
        },
      },
      timeouts: {
        script: 100_000,
      },
    },
  },
});
let report;
try {
  const page = path.relative(
    armorer,
    path.join(import.meta.dirname, "still.html"),
  );
  await call("POST", `/session/${sessionId}/url`, {
    url: `http://127.0.0.1:${server.address().port}/${page}`,
  });
  report = JSON.parse(
    await call("POST", `/session/${sessionId}/execute/async`, {
      args: [
        SIZES,
        text,
      ],
      script:
        "const [sizes, text, done] = arguments; stillAt(sizes, text).then(done);",
    }),
  );
} finally {
  await call("DELETE", `/session/${sessionId}`);
  driver.kill();
  server.close();
}
console.log(report.engine);
console.log(`${report.views.length} views, ${report.faults.length} faults`);
console.log(report.faults.join("\n"));
process.exit(report.faults.length ? 1 : 0);
