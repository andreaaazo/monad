// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Writes one tagged PDF per piece: node pdf.mjs <piece>...
import { writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";

const browser = await open();
for (const name of process.argv.slice(2)) {
  await browser.load(pathToFileURL(`${name}.html`).href, 1920, 1123);
  const { data } = await browser.send("Page.printToPDF", {
    generateDocumentOutline: true,
    generateTaggedPDF: true,
    preferCSSPageSize: true,
    printBackground: true,
  });
  writeFileSync(`out/${name}.pdf`, Buffer.from(data, "base64"));
}
await browser.close();
