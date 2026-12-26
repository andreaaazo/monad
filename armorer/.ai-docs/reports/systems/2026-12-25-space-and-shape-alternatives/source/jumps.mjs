// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
export const sweep = async (page, probed = "ARMORER_PROBE()") => {
  const steps = [];
  for (let width = 320; width <= 2560; width += 40) {
    await page.size(width, 900);
    await page.evaluate(
      "new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))",
    );
    const { tall, textAt, textWide } = await page.evaluate(probed);
    steps.push([
      width,
      tall,
      textAt,
      textWide,
    ]);
  }
  return steps;
};
export const jumpsOf = (steps) =>
  steps.slice(1).flatMap(([width, tall, at, wide], index) => {
    const [from, tallBefore, atBefore, wideBefore] = steps[index];
    const taller = Math.round((tall / tallBefore - 1) * 100);
    const narrower = wideBefore - wide;
    const moved = at - atBefore;
    return narrower > 8 || Math.abs(taller) > 12 || Math.abs(moved) > 40
      ? [
          {
            from,
            moved,
            narrower: Math.max(0, narrower),
            taller,
            to: width,
          },
        ]
      : [];
  });
