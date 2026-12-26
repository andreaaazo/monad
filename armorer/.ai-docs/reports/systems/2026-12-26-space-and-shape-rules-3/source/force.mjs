// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import "./states.js";

const { controls, passing } = globalThis.matrix;

export async function force(page) {
  await page.send("DOM.enable");
  await page.send("CSS.enable");
  const { root } = await page.send("DOM.getDocument", {
    depth: 0,
  });
  const find = async (selector) =>
    (
      await page.send("DOM.querySelector", {
        nodeId: root.nodeId,
        selector,
      })
    ).nodeId;
  for (const [at, one] of controls.entries()) {
    for (const [to, [, states]] of passing.entries()) {
      if (states.length === 0) continue;
      const it = `#c${at}-${to} [data-it]`;
      const pointer = states.filter((state) => state !== "focus");
      if (one.focus) {
        const inner = await find(`${it} ${one.focus}`);
        const outer = await find(it);
        const both = states.includes("focus")
          ? [
              "focus-within",
            ]
          : [];
        await page.send("CSS.forcePseudoState", {
          forcedPseudoClasses: [
            ...pointer,
            ...both,
          ],
          nodeId: outer,
        });
        await page.send("CSS.forcePseudoState", {
          forcedPseudoClasses: [
            ...pointer,
            ...(states.includes("focus")
              ? [
                  "focus",
                  "focus-visible",
                ]
              : []),
          ],
          nodeId: inner,
        });
      } else {
        await page.send("CSS.forcePseudoState", {
          forcedPseudoClasses: [
            ...pointer,
            ...(states.includes("focus")
              ? [
                  "focus",
                  "focus-visible",
                ]
              : []),
          ],
          nodeId: await find(it),
        });
      }
    }
  }
}
export const settle = (page) =>
  page.evaluate(
    "new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done(true))))",
  );
