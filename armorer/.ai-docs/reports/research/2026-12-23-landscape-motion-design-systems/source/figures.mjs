// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import path from "node:path";

const [library, executablePath, data, output] = process.argv.slice(2);
const { chromium } = await import(path.resolve(library, "index.mjs"));
const read = (name) => JSON.parse(fs.readFileSync(path.join(data, name)));
const scales = read("scales.json");
const dialogs = read("dialogs.json").systems;

const INK = "#15161C",
  SECOND = "#41414C",
  MUTED = "#7B7982",
  RULE = "#7883B2",
  HAIR = "#DAD8DD",
  PAGE = "#F3F1F4",
  RAISED = "#FDFBFE";
const text = (
  x,
  y,
  words,
  { size = 18, weight = 400, fill = INK, anchor = "start" } = {},
) =>
  `<text x="${x}" y="${y}" font-size="${size}" font-weight="${weight}" fill="${fill}" text-anchor="${anchor}">${words}</text>`;
const line = (x1, y1, x2, y2, stroke = HAIR, width = 1) =>
  `<line x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}" stroke="${stroke}" stroke-width="${width}"/>`;
const svg = (width, height, body) => ({
  height,
  html: `<body style="margin:0;background:${PAGE}"><svg width="${width}" height="${height}" font-family="Inter" style="display:block">${body}</svg></body>`,
  width,
});
const bar = (x, y, width, height, fill) =>
  width <= 0
    ? ""
    : width < 4
      ? `<rect x="${x}" y="${y}" width="${width}" height="${height}" fill="${fill}"/>`
      : `<path d="M${x} ${y}h${width - 4}a4 4 0 0 1 4 4v${height - 8}a4 4 0 0 1 -4 4h${-(width - 4)}z" fill="${fill}"/>`;

const NAMED = {
  ease: [
    0.25,
    0.1,
    0.25,
    1,
  ],
  "ease-in": [
    0.42,
    0,
    1,
    1,
  ],
  "ease-in-out": [
    0.42,
    0,
    0.58,
    1,
  ],
  "ease-out": [
    0,
    0,
    0.58,
    1,
  ],
  linear: [
    0,
    0,
    1,
    1,
  ],
};
const points = (easing) =>
  NAMED[easing] ?? easing.match(/-?[\d.]+/g).map(Number);
const bezier =
  ([x1, y1, x2, y2]) =>
  (time) => {
    const at = (a, b, s) =>
      3 * a * s * (1 - s) ** 2 + 3 * b * s * s * (1 - s) + s ** 3;
    let low = 0,
      high = 1;
    for (let i = 0; i < 40; i++) {
      const s = (low + high) / 2;
      if (at(x1, x2, s) < time) low = s;
      else high = s;
    }
    return at(y1, y2, (low + high) / 2);
  };

const isMove = (animation) =>
  Object.keys(animation.moves).some((p) => p !== "opacity");
const isFade = (animation) => "opacity" in animation.moves;
const lasts = ({ seenMs, animations }, kind) => {
  if (Math.max(...seenMs) === 0) return 0;
  return (
    Math.round(
      Math.max(0, ...animations.filter(kind).map((a) => a.delay + a.duration)) /
        5,
    ) * 5
  );
};

const drawScales = () => {
  const left = 170,
    right = 1390,
    top = 118,
    step = 42,
    names = Object.keys(scales);
  const x = (ms) => left + (ms / 1000) * (right - left),
    bottom = top + names.length * step;
  let body = text(
    32,
    46,
    "The general duration scale of twelve systems, in milliseconds",
    {
      size: 24,
      weight: 600,
    },
  );
  for (let ms = 0; ms <= 1000; ms += 100)
    body +=
      line(x(ms), top - 14, x(ms), bottom - 14) +
      text(x(ms), top - 28, ms, {
        anchor: "middle",
        fill: SECOND,
      });
  names.forEach((name, row) => {
    const y = top + row * step + 8;
    body += text(32, y + 6, name, {
      weight: 500,
    });
    for (const ms of scales[name].ms.filter((v) => v <= 1000))
      body += `<circle cx="${x(ms)}" cy="${y}" r="7" fill="${INK}" stroke="${PAGE}" stroke-width="2"/>`;
    if (scales[name].ms.some((v) => v > 1000))
      body += text(x(1000) - 6, y + 6, "and 5000", {
        anchor: "end",
        fill: SECOND,
      });
  });
  return svg(1440, bottom + 16, body);
};

const drawDialogs = () => {
  const columns = [
    [
      "Opens",
      "full",
      "open",
    ],
    [
      "Closes",
      "full",
      "close",
    ],
    [
      "Opens, reduced motion asked",
      "reduced",
      "open",
    ],
  ];
  const left = 190,
    wide = 400,
    scale = 290 / 500,
    top = 158,
    step = 62;
  const kind = (s) => {
    const r = dialogs[s].reduced.open,
      m = lasts(r, isMove),
      f = lasts(r, isFade);
    return m <= 1 && f <= 1 ? 3 : !m ? 2 : !f ? 1 : 0;
  };
  const names = Object.keys(dialogs).sort(
      (a, b) => kind(a) - kind(b) || a.localeCompare(b),
    ),
    bottom = top + names.length * step;
  let body = text(
    32,
    46,
    "How long the dialog of each system moves and fades, in milliseconds",
    {
      size: 24,
      weight: 600,
    },
  );
  body +=
    bar(32, 68, 28, 12, INK) +
    text(70, 80, "position, scale or height") +
    bar(300, 68, 28, 12, MUTED) +
    text(338, 80, "opacity, backdrop included");
  columns.forEach(([title], c) => {
    body +=
      text(left + c * wide, 126, title, {
        weight: 600,
      }) + line(left + c * wide, top - 14, left + c * wide, bottom - 8, RULE);
  });
  names.forEach((name, row) => {
    const y = top + row * step;
    body += text(32, y + 24, name, {
      weight: 500,
    });
    columns.forEach(([, mode, phase], c) => {
      const origin = left + c * wide,
        measured = dialogs[name][mode][phase];
      const cut = name === "GitLab" && phase === "close" && mode === "full";
      const move = cut ? 150 : lasts(measured, isMove),
        fade = lasts(measured, isFade);
      if (move <= 1 && fade <= 1) {
        body += text(origin + 12, y + 24, "at once", {
          fill: SECOND,
        });
        return;
      }
      body +=
        bar(origin, y, move * scale, 16, INK) +
        (move ? text(origin + move * scale + 8, y + 14, move) : "");
      body +=
        bar(origin, y + 20, fade * scale, 16, MUTED) +
        (fade ? text(origin + fade * scale + 8, y + 35, fade) : "");
    });
  });
  return svg(1440, bottom + 8, body);
};

const drawCurves = () => {
  const side = 200,
    gapX = 72,
    gapY = 84,
    left = 44,
    top = 150,
    names = Object.keys(dialogs);
  let body = text(
    32,
    46,
    "The curves of the dialog as it opens and closes: share of the change over share of the time",
    {
      size: 24,
      weight: 600,
    },
  );
  body +=
    line(32, 76, 60, 76, INK, 3) +
    text(70, 82, "opens") +
    line(150, 76, 178, 76, MUTED, 3) +
    text(188, 82, "closes");
  names.forEach((name, i) => {
    const x0 = left + (i % 5) * (side + gapX),
      y0 = top + Math.floor(i / 5) * (side + gapY);
    body +=
      text(x0, y0 - 14, name, {
        weight: 500,
      }) +
      line(x0, y0 + side, x0 + side, y0 + side, RULE) +
      line(x0, y0, x0, y0 + side, RULE);
    const curve = ({ animations }, stroke) => {
      const move = animations.find(isMove) ?? animations.find(isFade);
      if (!move) return "";
      const f = bezier(points(move.easing));
      const d = Array.from(
        {
          length: 101,
        },
        (_, n) =>
          `${(x0 + (n / 100) * side).toFixed(1)} ${(y0 + side - f(n / 100) * side).toFixed(1)}`,
      ).join("L");
      return `<path d="M${d}" fill="none" stroke="${stroke}" stroke-width="3" stroke-linejoin="round"/>`;
    };
    body +=
      curve(dialogs[name].full.close, MUTED) +
      curve(dialogs[name].full.open, INK);
    const easing = (phase) => {
      const { animations } = dialogs[name].full[phase];
      return (animations.find(isMove) ?? animations.find(isFade))?.easing;
    };
    if (easing("close") === easing("open"))
      body += text(x0 + side - 6, y0 + side - 12, "closes the same", {
        anchor: "end",
        fill: SECOND,
      });
    if (!easing("close"))
      body += text(x0 + side - 6, y0 + side - 12, "closes at once", {
        anchor: "end",
        fill: SECOND,
      });
  });
  return svg(1440, top + 2 * side + gapY + 28, body);
};

const drawModels = () => {
  const times = [
      0,
      50,
      100,
      150,
      250,
    ],
    left = 330,
    wide = 212,
    tall = 150,
    top = 120,
    step = 178,
    ease = bezier([
      0,
      0,
      0.3,
      1,
    ]);
  const rows = [
    [
      "Nothing changes",
      "it moves and fades: 3 of 10",
      true,
      true,
    ],
    [
      "Fade removed",
      "it still moves: 1 of 10",
      true,
      false,
    ],
    [
      "Movement removed",
      "it still fades: 1 of 10",
      false,
      true,
    ],
    [
      "All removed",
      "it is there at once: 5 of 10",
      false,
      false,
    ],
  ];
  let body = text(
    32,
    46,
    "Four outcomes of the setting of reduced motion, on a dialog that opens in 250 ms",
    {
      size: 24,
      weight: 600,
    },
  );
  times.forEach((ms, c) => {
    body += text(left + c * wide, 96, `${ms} ms`, {
      fill: SECOND,
    });
  });
  rows.forEach(([name, note, moves, fades], r) => {
    const y = top + r * step;
    body +=
      text(32, y + 28, name, {
        weight: 600,
      }) +
      text(32, y + 56, note, {
        fill: SECOND,
      });
    times.forEach((ms, c) => {
      const p = ease(ms / 250),
        x = left + c * wide,
        shift = moves ? -24 * (1 - p) : 0,
        opacity = fades ? p : 1;
      body += `<rect x="${x}" y="${y}" width="196" height="${tall}" fill="${RAISED}"/><rect x="${x}" y="${y}" width="196" height="${tall}" fill="${INK}" opacity="${0.4 * opacity}"/>`;
      body += `<g opacity="${opacity}" transform="translate(0 ${shift.toFixed(2)})"><rect x="${x + 38}" y="${y + 42}" width="120" height="72" rx="4" fill="${RAISED}"/>${bar(x + 50, y + 56, 64, 8, INK)}${bar(x + 50, y + 72, 92, 6, MUTED)}${bar(x + 50, y + 84, 80, 6, MUTED)}</g>`;
      body += line(x + 24, y + 42, x + 34, y + 42, RULE, 2);
    });
  });
  return svg(1440, top + rows.length * step, body);
};

const browser = await chromium.launch({
  executablePath,
});
fs.mkdirSync(output, {
  recursive: true,
});
await Promise.all(
  Object.entries({
    curves: drawCurves(),
    dialogs: drawDialogs(),
    "reduced-models": drawModels(),
    scales: drawScales(),
  }).map(async ([name, { width, height, html }]) => {
    const page = await browser.newPage({
      viewport: {
        height,
        width,
      },
    });
    await page.setContent(html);
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({
      path: path.join(output, `${name}.png`),
    });
  }),
);
await browser.close();
