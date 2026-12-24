// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { end, open } from "./lab.mjs";

const page = await open({
  more: {
    replay: 1,
  },
  page: "brand",
});
const address = new URL(page.url());
address.searchParams.delete("held");
address.searchParams.delete("pace");
await page.goto(address.href);
await page.waitForFunction(() => !document.querySelector("canvas").hidden);
const see = async (when) =>
  console.log(
    when,
    JSON.stringify(
      await page.evaluate(() => ({
        lines: !document.querySelector("canvas").hidden,
        picture: !document.querySelector(".last").hidden,
        token: getComputedStyle(document.documentElement).getPropertyValue(
          "--motion-signature-gather-duration",
        ),
      })),
    ),
  );
await see("the signature runs");
await page.emulateMedia({
  reducedMotion: "reduce",
});
await page.waitForTimeout(1300);
await see("1300 ms after the setting");
await end();
