// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Renders pieces, each on the canvas its content names: node shoot.mjs <piece>[:dark|:blind][@scale]...
import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";

const pieces = JSON.parse(readFileSync("pieces.json", "utf8"));
const layout = (medium) =>
  JSON.parse(readFileSync(`tokens/medium/${medium}.layout.tokens.json`, "utf8"))
    .layout.canvas;
export const canvas = (name) => {
  const { canvas: own, medium } = pieces[name.replace(/^trial-[a-z]+-/, "")];
  if (own) return own;
  const { height, width } = layout(medium);
  return [
    width.$value.value,
    height.$value.value,
  ];
};
const boxes = () => {
  const rows = [];
  const walk = document.createTreeWalker(
    document.querySelector("main"),
    NodeFilter.SHOW_TEXT,
  );
  while (walk.nextNode()) {
    const range = document.createRange();
    range.selectNodeContents(walk.currentNode);
    const size = parseFloat(
      getComputedStyle(walk.currentNode.parentElement).fontSize,
    );
    for (const { bottom, left, top, width } of range.getClientRects())
      if (width > 1)
        rows.push([
          left,
          (top + bottom) / 2 - 0.42 * size,
          width,
          1.02 * size,
        ]);
  }
  for (const [left, top, width, height] of rows)
    document.body.insertAdjacentHTML(
      "beforeend",
      `<i style="position:absolute;background:#8a8a8a;left:${left}px;top:${top}px;width:${width}px;height:${height}px"></i>`,
    );
};

if (import.meta.filename === process.argv[1]) {
  const browser = await open();
  for (const asked of process.argv.slice(2)) {
    const { how, name, scale } = asked.match(
      /^(?<name>[\w-]+)(:(?<how>\w+))?(@(?<scale>[\d.]+))?$/,
    ).groups;
    const [width, height] = canvas(name);
    await browser.load(
      pathToFileURL(`${name}.html`).href,
      width,
      height,
      how === "dark" ? "dark" : undefined,
    );
    if (how === "blind") await browser.run(`(${boxes})()`);
    const { data } = await browser.send("Page.captureScreenshot", {
      clip: {
        height,
        scale: Number(scale ?? 1),
        width,
        x: 0,
        y: 0,
      },
      format: "png",
    });
    const out = [
      name,
      how,
      scale,
    ]
      .filter(Boolean)
      .join("-");
    writeFileSync(`out/${out}.png`, Buffer.from(data, "base64"));
  }
  await browser.close();
}
