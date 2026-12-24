// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import path from "node:path";

const [library, executablePath, output, ...only] = process.argv.slice(2);
const { chromium } = await import(path.resolve(library, "index.mjs"));
const RUNS = 3;
const WATCH_MS = 1100;

const DIALOGS = {
  "Ant Design": {
    button: "Open Modal",
    url: "https://ant.design/components/modal",
  },
  Atlassian: {
    button: "Open modal",
    url: "https://atlassian.design/components/modal-dialog/examples",
  },
  Carbon: {
    button: "Launch modal",
    url: "https://react.carbondesignsystem.com/iframe.html?id=components-modal--with-state-manager&viewMode=story",
  },
  Cloudscape: {
    button: "Open modal",
    url: "https://cloudscape.design/components/modal/?tabId=playground",
  },
  Fluent: {
    button: "Open dialog",
    url: "https://storybooks.fluentui.dev/react/iframe.html?id=components-dialog--default&viewMode=story",
  },
  GitLab: {
    button: "Edit status",
    url: "https://design.gitlab.com/components/modal",
  },
  Material: {
    css: "md-filled-button",
    url: "https://material-web.dev/components/dialog/stories/",
  },
  Primer: {
    button: "Show dialog",
    url: "https://primer.style/product/components/dialog/",
  },
  Radix: {
    button: "Edit profile",
    url: "https://www.radix-ui.com/themes/docs/components/dialog",
  },
  Spectrum: {
    button: "Open dialog",
    url: "https://spectrum.adobe.com/web/rsp/components/standard-dialog",
  },
};

const watch = async (opener, { action, ms }) => {
  const MOVING = new Set([
    "opacity",
    "transform",
    "scale",
    "translate",
    "height",
  ]);
  const roots = (root) => [
    root,
    ...[
      ...root.querySelectorAll("*"),
    ]
      .filter((e) => e.shadowRoot)
      .flatMap((e) => roots(e.shadowRoot)),
  ];
  const parent = (e) =>
    e.assignedSlot ?? e.parentElement ?? e.getRootNode().host;
  const inOpener = (e) => {
    for (let n = e; n; n = parent(n)) if (n === opener) return true;
    return false;
  };
  const found = new Map();
  const start = performance.now();
  let first = null,
    last = null;
  if (action === "open") opener.click();
  else document.dispatchEvent(new Event("armorer-close"));
  await new Promise((done) => {
    const step = () => {
      const now = performance.now() - start;
      for (const root of roots(document))
        for (const animation of root.getAnimations()) {
          const effect = animation.effect,
            target = effect?.target;
          if (
            !target ||
            animation.playState !== "running" ||
            inOpener(target) ||
            /ant-wave/.test(target.className)
          )
            continue;
          if (!(animation.timeline instanceof DocumentTimeline)) continue;
          const frames = effect.getKeyframes();
          const properties = [
            ...new Set(frames.flatMap(Object.keys)),
          ].filter(
            (p) =>
              MOVING.has(p) &&
              String(frames[0][p]) !== String(frames.at(-1)[p]),
          );
          if (!properties.length) continue;
          first ??= now;
          last = now;
          if (!found.has(animation)) {
            const timing = effect.getTiming();
            found.set(animation, {
              delay: timing.delay,
              duration: Math.round(timing.duration * 100) / 100,
              easing:
                animation instanceof CSSAnimation || timing.easing === "linear"
                  ? frames[0].easing
                  : timing.easing,
              moves: Object.fromEntries(
                properties.map((p) => [
                  p,
                  `${frames[0][p]} > ${frames.at(-1)[p]}`,
                ]),
              ),
              on:
                (target.getAttribute("role") ?? target.tagName.toLowerCase()) +
                (effect.pseudoElement ?? ""),
            });
          }
        }
      if (now < ms) requestAnimationFrame(step);
      else done();
    };
    step();
  });
  return {
    animations: [
      ...found.values(),
    ],
    seenMs: first === null ? 0 : Math.round(last - first),
  };
};

const measure = async (browser, system, reducedMotion) => {
  const { url, button, css } = DIALOGS[system];
  const context = await browser.newContext({
    reducedMotion,
    viewport: {
      height: 900,
      width: 1440,
    },
  });
  const page = await context.newPage();
  await page.goto(url, {
    timeout: 25000,
    waitUntil: "domcontentloaded",
  });
  let opener;
  for (
    const deadline = Date.now() + 25000;
    !opener && Date.now() < deadline;
    await page.waitForTimeout(250)
  ) {
    for (const frame of page.frames()) {
      const candidate = (
        css
          ? frame.locator(css)
          : frame.getByRole("button", {
              name: button,
            })
      ).first();
      if (await candidate.isVisible().catch(() => false)) {
        opener = candidate;
        break;
      }
    }
  }
  if (!opener) throw new Error(`${system}: no opener`);
  await page.waitForTimeout(4000);
  await opener.scrollIntoViewIfNeeded();
  await page.waitForTimeout(300);
  const handle = await opener.elementHandle();
  const runs = [];
  for (let run = 0; run < RUNS; run++) {
    const open = await handle.evaluate(watch, {
      action: "open",
      ms: WATCH_MS,
    });
    const closing = handle.evaluate(watch, {
      action: "close",
      ms: WATCH_MS,
    });
    await page.keyboard.press("Escape");
    runs.push({
      close: await closing,
      open,
    });
  }
  await context.close();
  return {
    close: {
      animations: runs[0].close.animations,
      seenMs: runs.map((r) => r.close.seenMs),
    },
    open: {
      animations: runs[0].open.animations,
      seenMs: runs.map((r) => r.open.seenMs),
    },
  };
};

const browser = await chromium.launch({
  executablePath,
});
const systems = Object.keys(DIALOGS).filter(
  (s) => !only.length || only.includes(s),
);
const results = Object.fromEntries(
  systems.map((s) => [
    s,
    {
      url: DIALOGS[s].url,
    },
  ]),
);
const jobs = systems.flatMap((s) => [
  [
    s,
    "full",
    "no-preference",
  ],
  [
    s,
    "reduced",
    "reduce",
  ],
]);
await Promise.all(
  Array.from(
    {
      length: 5,
    },
    async () => {
      for (let job; (job = jobs.shift()); ) {
        const [system, name, mode] = job;
        results[system][name] = await measure(browser, system, mode).catch(
          (e) => ({
            error: String(e).slice(0, 200),
          }),
        );
      }
    },
  ),
);
fs.writeFileSync(
  output,
  `${JSON.stringify(
    {
      browser: browser.version(),
      date: new Date().toISOString().slice(0, 10),
      runs: RUNS,
      systems: results,
    },
    null,
    1,
  )}\n`,
);
await browser.close();
