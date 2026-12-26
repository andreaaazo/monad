// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

export const launch = async (program) => {
  const profile = await mkdtemp(join(tmpdir(), "armorer-"));
  const child = spawn(
    program,
    [
      "--remote-debugging-port=0",
      `--user-data-dir=${profile}`,
      "--allow-file-access-from-files",
      "--hide-scrollbars",
      "--force-color-profile=srgb",
      "--disable-gpu",
      "--no-sandbox",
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
  const address = await new Promise((resolve, reject) => {
    let said = "";
    child.stderr.on("data", (chunk) => {
      said += chunk;
      const found = said.match(/ws:\/\/\S+/);
      if (found) resolve(found[0]);
    });
    child.on("exit", () => reject(new Error(said)));
  });
  const socket = new WebSocket(address);
  await new Promise((resolve) => socket.addEventListener("open", resolve));
  const waiting = new Map();
  const heard = [];
  let last = 0;
  socket.addEventListener("message", ({ data }) => {
    const message = JSON.parse(data);
    if (message.id) {
      const { resolve, reject } = waiting.get(message.id);
      waiting.delete(message.id);
      if (message.error) reject(new Error(message.error.message));
      else resolve(message.result);
      return;
    }
    for (const listener of heard) listener(message);
  });
  const send = (method, params = {}, sessionId = undefined) =>
    new Promise((resolve, reject) => {
      last += 1;
      waiting.set(last, {
        reject,
        resolve,
      });
      socket.send(
        JSON.stringify({
          id: last,
          method,
          params,
          sessionId,
        }),
      );
    });
  const open = async () => {
    const { targetId } = await send("Target.createTarget", {
      url: "about:blank",
    });
    const { sessionId } = await send("Target.attachToTarget", {
      flatten: true,
      targetId,
    });
    const say = (method, params) => send(method, params, sessionId);
    const errors = [];
    heard.push((message) => {
      if (message.sessionId !== sessionId) return;
      if (message.method === "Runtime.exceptionThrown") {
        errors.push(
          message.params.exceptionDetails.exception?.description ??
            message.params.exceptionDetails.text,
        );
      }
    });
    await say("Page.enable");
    await say("Runtime.enable");
    const evaluate = async (expression) => {
      const { result, exceptionDetails } = await say("Runtime.evaluate", {
        awaitPromise: true,
        expression,
        returnByValue: true,
      });
      if (exceptionDetails) {
        throw new Error(
          exceptionDetails.exception?.description ?? exceptionDetails.text,
        );
      }
      return result.value;
    };
    return {
      close: () =>
        send("Target.closeTarget", {
          targetId,
        }),
      errors,
      evaluate,
      go: async (url) => {
        errors.length = 0;
        await say("Page.navigate", {
          url,
        });
        for (let turn = 0; turn < 200; turn += 1) {
          const ready = await evaluate(
            `location.href === ${JSON.stringify(url)} && document.readyState === "complete" && "ready" in document.documentElement.dataset`,
          ).catch(() => false);
          if (ready) {
            await evaluate(
              "new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 60))))",
            );
            return;
          }
          await new Promise((resolve) => setTimeout(resolve, 50));
        }
        throw new Error(`never ready: ${url}\n${errors.join("\n")}`);
      },
      prefer: (features) =>
        say("Emulation.setEmulatedMedia", {
          features: Object.entries(features).map(([name, value]) => ({
            name,
            value,
          })),
        }),
      say,
      shoot: async (options = {}) => {
        const { data } = await say("Page.captureScreenshot", {
          format: "png",
          ...options,
        });
        return Buffer.from(data, "base64");
      },
      size: (width, height, scale = 1) =>
        say("Emulation.setDeviceMetricsOverride", {
          deviceScaleFactor: scale,
          height,
          mobile: false,
          width,
        }),
    };
  };
  return {
    close: async () => {
      socket.close();
      child.kill();
      await new Promise((resolve) => child.on("exit", resolve));
      await rm(profile, {
        force: true,
        recursive: true,
      });
    },
    open,
  };
};
