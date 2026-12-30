// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
export async function launch(bin) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "prof-"));
  const p = spawn(
    bin,
    [
      "--headless",
      "--no-sandbox",
      "--host-resolver-rules=MAP * ~NOTFOUND",
      "--remote-debugging-port=0",
      "--no-first-run",
      "--hide-scrollbars",
      "--allow-file-access-from-files",
      "--user-data-dir=" + dir,
      "about:blank",
    ],
    {
      stdio: [
        "ignore",
        "ignore",
        "pipe",
      ],
    },
  );
  const ws = await new Promise((ok, no) => {
    let b = "";
    p.stderr.on("data", (d) => {
      b += d;
      const m = b.match(/ws:\/\/\S+/);
      if (m) ok(m[0]);
    });
    p.on("exit", () => no(new Error("no browser " + b)));
  });
  const s = new WebSocket(ws);
  await new Promise((r) => (s.onopen = r));
  let id = 0;
  const wait = new Map(),
    ev = [];
  s.onmessage = (m) => {
    const d = JSON.parse(m.data);
    if (d.id) {
      const w = wait.get(d.id);
      wait.delete(d.id);
      d.error ? w[1](new Error(JSON.stringify(d.error))) : w[0](d.result);
    } else for (const e of ev) e(d);
  };
  const send = (method, params = {}, sessionId) =>
    new Promise((ok, no) => {
      const i = ++id;
      wait.set(i, [
        ok,
        no,
      ]);
      s.send(
        JSON.stringify({
          id: i,
          method,
          params,
          sessionId,
        }),
      );
    });
  return {
    close() {
      s.close();
      p.kill("SIGKILL");
      setTimeout(
        () =>
          fs.rmSync(dir, {
            force: true,
            recursive: true,
          }),
        300,
      );
    },
    async page(url, o = {}) {
      const { targetId } = await send("Target.createTarget", {
        url: "about:blank",
      });
      const { sessionId } = await send("Target.attachToTarget", {
        flatten: true,
        targetId,
      });
      const S = (m, p) => send(m, p, sessionId);
      await S("Page.enable");
      await S("Runtime.enable");
      await S("Emulation.setDeviceMetricsOverride", {
        deviceScaleFactor: o.dpr || 1,
        height: o.h || 900,
        mobile: !!o.mobile,
        width: o.w || 1440,
      });
      await S("Emulation.setEmulatedMedia", {
        features: [
          {
            name: "prefers-color-scheme",
            value: o.dark ? "dark" : "light",
          },
          ...(o.forced
            ? [
                {
                  name: "forced-colors",
                  value: "active",
                },
              ]
            : []),
        ],
        media: o.media || "",
      });
      const loaded = new Promise((r) =>
        ev.push((d) => {
          if (d.sessionId === sessionId && d.method === "Page.loadEventFired")
            r();
        }),
      );
      await S("Page.navigate", {
        url,
      });
      await loaded;
      const ev_ = async (x) => {
        const r = await S("Runtime.evaluate", {
          awaitPromise: true,
          expression: x,
          returnByValue: true,
        });
        if (r.exceptionDetails)
          throw new Error(JSON.stringify(r.exceptionDetails));
        return r.result.value;
      };
      await ev_("document.fonts.ready.then(()=>1)");
      return {
        async close() {
          await send("Target.closeTarget", {
            targetId,
          });
        },
        eval: ev_,
        async pdf(file, p = {}) {
          const { data } = await S("Page.printToPDF", {
            preferCSSPageSize: true,
            printBackground: true,
            ...p,
          });
          fs.writeFileSync(file, Buffer.from(data, "base64"));
        },
        S,
        async settle() {
          await ev_(
            "document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))).then(()=>1)",
          );
        },
        async shot(file, full = true, clip) {
          const { data } = await S("Page.captureScreenshot", {
            captureBeyondViewport: full,
            format: "png",
            ...(clip
              ? {
                  clip: {
                    ...clip,
                    scale: 1,
                  },
                }
              : {}),
          });
          fs.writeFileSync(file, Buffer.from(data, "base64"));
        },
        async size(w, h, dpr = 1, mobile = false) {
          await S("Emulation.setDeviceMetricsOverride", {
            deviceScaleFactor: dpr,
            height: h,
            mobile,
            width: w,
          });
        },
      };
    },
  };
}
export const PIN =
  process.env.HOME +
  "/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112/chrome-headless-shell";
