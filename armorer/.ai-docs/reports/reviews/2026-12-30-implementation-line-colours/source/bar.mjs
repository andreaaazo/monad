// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";

const [, , shoot, page, out] = process.argv;
const { browser } = await import(shoot);
const chrome = await browser();
for (const medium of [
  "window",
  "forced",
]) {
  const tab = await chrome.page({
    forced: medium === "forced",
    height: 240,
    theme: "dark",
    width: 640,
  });
  await tab.open(`file://${page}`);
  await tab.shot(`${out}/${medium}.png`, {
    whole: true,
  });
}
const sheet = await chrome.page({
  width: 640,
});
await sheet.open(`file://${page}`);
const { data } = await sheet.send("Page.printToPDF", {
  marginBottom: 0,
  marginLeft: 0,
  marginRight: 0,
  marginTop: 0,
  paperHeight: 2.5,
  paperWidth: 640 / 96,
  printBackground: false,
});
fs.writeFileSync(`${out}/paper.pdf`, Buffer.from(data, "base64"));
await chrome.close();
