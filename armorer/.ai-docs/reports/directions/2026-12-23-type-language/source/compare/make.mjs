// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";

const names = JSON.parse(process.argv[2]);
const sheet = (name, file, w, h, scale) => {
  const cells = Object.entries(names)
    .map(
      ([k, v]) =>
        `<figure><figcaption>${k}. ${v}</figcaption><div style="width:${w * scale}px;height:${h * scale}px;overflow:hidden"><img src="../${k}/out/${file}" style="width:${w * scale}px;display:block" alt=""></div></figure>`,
    )
    .join("");
  writeFileSync(
    new URL(`${name}.html`, import.meta.url),
    `<!doctype html><html lang="en"><meta charset="utf-8"><title>${name}</title><link rel="stylesheet" href="../kit/fonts.css"><style>body{margin:0;padding:24px;display:flex;gap:24px;background:#8d8c93;width:max-content;font:500 20px/28px Inter}figure{margin:0}figcaption{margin-bottom:8px;color:#000}</style>${cells}</html>`,
  );
  console.log(
    `${name} ${Math.ceil(3 * w * scale + 96)} ${Math.ceil(h * scale + 84)}`,
  );
};
sheet("evidence", "evidence-light.png", 1440, 900, 0.667);
sheet("evidence-dark", "evidence-dark.png", 1440, 900, 0.667);
sheet("evidence-full", "evidence-full-light.png", 1440, 2900, 0.5);
sheet("phone", "evidence-phone.png", 390, 844, 1);
sheet("brand", "brand.png", 1440, 900, 0.667);
sheet("product", "product-light.png", 1440, 900, 0.667);
sheet("cv", "cv.png", 1191, 1684, 0.667);
sheet("slide", "slide.png", 1920, 1080, 0.5);
sheet("cover", "cover.png", 1200, 630, 0.8);
sheet("cover-390", "cover-390.png", 390, 205, 1);
