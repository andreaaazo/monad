// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const out = [];
  const bad = (rule, name, text) =>
    out.push({
      rule,
      what: String(text),
      where: String(name),
    });
  const box = (e) => e.getBoundingClientRect();
  const hit = (a, b) =>
    a.left < b.right - 0.5 &&
    b.left < a.right - 0.5 &&
    a.top < b.bottom - 0.5 &&
    b.top < a.bottom - 0.5;
  const words = [
    ...document.querySelectorAll(".s-name,.s-foot,.c-claim,.c-label p,.c-who"),
  ].map((e) => {
    const range = document.createRange();
    range.selectNodeContents(e);
    return {
      box: range.getBoundingClientRect(),
      line: Math.min(
        parseFloat(getComputedStyle(e).lineHeight),
        range.getClientRects()[0].height,
      ),
      name: e.className || "label",
      size: parseFloat(getComputedStyle(e).fontSize),
      text: e.textContent.slice(0, 40),
    };
  });
  const glyphs = (w) => {
    const pad = Math.max(0, (w.line - 0.76 * w.size) / 2);
    return {
      bottom: w.box.bottom - pad,
      left: w.box.left,
      right: w.box.right,
      top: w.box.top + pad,
    };
  };
  const page = box(document.querySelector(".canvas"));
  document.querySelectorAll(".c-shape").forEach((one, i) => {
    const r = RUNS[i],
      zero = box(one.querySelector(".s-zero")).top,
      runs = [
        ...one.querySelectorAll(".s-run"),
      ].map(box),
      values = r.groups.flatMap((g) =>
        [
          ...g,
        ].sort((a, b) => a - b),
      ),
      high = Math.max(...values),
      full = zero - Math.min(...runs.map((b) => b.top + b.height / 2));
    if (runs.length !== values.length)
      bad("every run", i, `${runs.length} of ${values.length}`);
    runs.forEach((b, k) => {
      const off = zero - (b.top + b.height / 2) - (values[k] / high) * full;
      if (Math.abs(off) > 1.01)
        bad("true distance", i, `${values[k]}: ${off.toFixed(1)}`);
      if (b.width < 1.3 * b.height)
        bad("a run is a line", i, `${b.width.toFixed(1)} by ${b.height}`);
    });
    const values_ = [
      ...one.querySelectorAll(".s-value"),
    ].map(box);
    let at = 0;
    r.groups.forEach((g, k) => {
      const s = [
          ...g,
        ].sort((a, b) => a - b),
        m = s.length >> 1,
        level =
          zero - ((s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2) / high) * full,
        b = values_[k],
        mine = runs.slice(at, at + s.length);
      at += s.length;
      if (!b || Math.abs((b.top + b.bottom) / 2 - level) > LEAST)
        bad(
          "the value on its line",
          i,
          `${k}: ${b ? ((b.top + b.bottom) / 2 - level).toFixed() : "none"}`,
        );
      else if (b.right < mine[0].left || b.left > mine.at(-1).right)
        bad("the value on its line", i, `${k}: beside its runs`);
    });
    words.forEach((w) =>
      runs.forEach((b) => {
        if (hit(glyphs(w), b)) bad("words off the runs", i, w.text);
      }),
    );
  });
  const thick = [
      ...document.querySelectorAll(".c-thick"),
    ].map(box),
    nodes = document.querySelectorAll(".c-node").length;
  if (
    PAGE &&
    (thick.length !== RUNS.filter((r) => r.holds).length ||
      nodes !== Math.min(1, thick.length))
  )
    bad(
      "the mark follows the rule",
      "page",
      `${thick.length} steps, ${nodes} nodes`,
    );
  words.forEach((a, i) => {
    if (a.size < LEAST) bad("text size", a.text, a.size);
    if (
      a.box.right > page.right - 20 ||
      a.box.bottom > page.bottom ||
      a.box.left < 0
    )
      bad("inside the canvas", a.text, Math.round(a.box.right));
    words.slice(i + 1).forEach((b) => {
      if (hit(glyphs(a), glyphs(b))) bad("words apart", a.text, b.text);
    });
    const slim = glyphs(a);
    if (!a.name.includes("claim"))
      document.querySelectorAll(".c-line").forEach((l) => {
        if (hit(slim, box(l))) bad("words off the lines", a.text, "");
      });
    thick.forEach((b) => {
      if (hit(a.box, b)) bad("words off the step", a.text, "");
    });
  });
  return JSON.stringify({
    out,
  });
})();
