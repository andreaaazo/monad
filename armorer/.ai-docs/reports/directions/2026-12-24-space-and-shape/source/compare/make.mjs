// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";

const routes = JSON.parse(process.argv[2]);
const sheet = (name, files, w, h, scale) => {
  const row = (file) =>
    Object.entries(routes)
      .map(
        ([key, says]) =>
          `<figure><figcaption>${says ? `${key}. ${says}` : key}</figcaption><div style="width:${w * scale}px;height:${h * scale}px"><img src="../${key}/out/${file}" style="width:${w * scale}px" alt=""></div></figure>`,
      )
      .join("");
  writeFileSync(
    new URL(`${name}.html`, import.meta.url),
    `<!doctype html><html lang="en"><meta charset="utf-8"><title>${name}</title><link rel="stylesheet" href="../kit/fonts.css"><style>body{margin:0;padding:24px;display:grid;gap:24px;grid-template-columns:repeat(${Object.keys(routes).length},max-content);background:#8d8c93;width:max-content;font:500 20px/28px Inter}figure{margin:0}figure div{overflow:hidden}img{display:block}figcaption{margin-bottom:8px;color:#000}</style>${files.map(row).join("")}</html>`,
  );
  const n = Object.keys(routes).length;
  console.log(
    `${name} ${Math.ceil(n * w * scale + 24 * (n + 1))} ${Math.ceil(files.length * (h * scale + 60) + 24)}`,
  );
};
sheet(
  "evidence",
  [
    "evidence-light.png",
    "bars-evidence.png",
  ],
  1440,
  900,
  0.6,
);
sheet(
  "evidence-dark",
  [
    "evidence-dark.png",
  ],
  1440,
  900,
  0.6,
);
sheet(
  "evidence-full",
  [
    "evidence-full-light.png",
  ],
  1440,
  3000,
  0.5,
);
sheet(
  "phone",
  [
    "evidence-phone.png",
  ],
  390,
  1600,
  1,
);
sheet(
  "brand",
  [
    "brand.png",
  ],
  1440,
  900,
  0.6,
);
sheet(
  "product",
  [
    "product-light.png",
    "product-dark.png",
  ],
  1440,
  900,
  0.6,
);
sheet(
  "covers",
  [
    "menu-light.png",
    "dialog-dark.png",
  ],
  1440,
  900,
  0.6,
);
sheet(
  "forced",
  [
    "menu-forced-dark.png",
    "dialog-forced-light.png",
  ],
  1440,
  900,
  0.6,
);
sheet(
  "cv",
  [
    "cv.png",
  ],
  1190,
  1684,
  0.667,
);
sheet(
  "slide",
  [
    "slide.png",
  ],
  1920,
  1080,
  0.45,
);
sheet(
  "cover",
  [
    "cover.png",
  ],
  1200,
  630,
  0.7,
);
sheet(
  "cover-390",
  [
    "cover-390.png",
  ],
  390,
  205,
  1,
);
