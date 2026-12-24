// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const out = [],
    facts = [];
  const bad = (rule, where, what) =>
    out.push({
      rule,
      what,
      where,
    });
  const px = (v) => Number.parseFloat(v) || 0;
  const up = (l) =>
    [
      ...l,
    ].sort((a, b) => a - b);
  const median = (l) => {
    const s = up(l),
      m = s.length >> 1;
    return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2;
  };
  const key = (r) =>
    `${r.measure}|${r.groups.map((g) => g.runs.length).join()}|${median(r.groups.at(-1).runs)}`;
  const seen = (e) => {
    const s = getComputedStyle(e),
      b = e.getBoundingClientRect();
    return (
      s.visibility !== "hidden" &&
      s.display !== "none" &&
      !e.closest(".hidden") &&
      !(e.closest("thead, .t-unit")?.getBoundingClientRect().width < 2) &&
      b.width > 1.5 &&
      b.height > 1.5
    );
  };
  const mark = (e) => {
    const b = e.getBoundingClientRect(),
      s = getComputedStyle(e, "::before");
    if (s.borderTopStyle === "none" || !px(s.borderTopWidth)) return null;
    const t = px(s.borderTopWidth),
      bottom = b.bottom - px(s.bottom);
    return {
      left: b.left + px(s.left),
      mid: bottom - t / 2,
      right: b.right - px(s.right),
      t,
    };
  };
  const words = (root) => {
    const list = [],
      walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const n = walk.currentNode;
      if (
        !n.data.trim() ||
        !seen(n.parentElement) ||
        n.parentElement.closest(".d-value:not(.mid)")?.getBoundingClientRect()
          .width < 2
      )
        continue;
      const g = document.createRange();
      g.selectNodeContents(n);
      const f = px(getComputedStyle(n.parentElement).fontSize);
      for (const b of g.getClientRects())
        if (b.width > 1.5) {
          const m = (b.top + b.bottom) / 2;
          list.push({
            bottom: m + f * 0.38,
            f,
            left: b.left,
            right: b.right,
            text: n.data.trim(),
            top: m - f * 0.38,
          });
        }
    }
    return list;
  };
  const hit = (a, b) =>
    Math.min(a.right, b.right) - Math.max(a.left, b.left) > 0.5 &&
    Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > 0.5;
  const nodes = [];
  document.querySelectorAll(".plot:not(.row)").forEach((p, i) => {
    const name = p.querySelector("table").getAttribute("aria-label"),
      groups = [
        ...p.querySelectorAll(".d-group"),
      ];
    if (name.includes("per cent")) return;
    const texts = groups.map((g) => g.querySelectorAll(".d-run").length).join();
    const r = RAW.find(
      (x) =>
        name.startsWith(x.measure) &&
        x.groups.map((g) => g.runs.length).join() === texts &&
        (!x.groups[0].runs.length || true) &&
        x.groups.every((g, k) => {
          const v = [
            ...groups[k].querySelectorAll(".d-value"),
          ].map((e) => Number.parseFloat(e.textContent));
          return up(g.runs).every(
            (y, q) => q === (v.length - 1) >> 1 || Math.abs(y - v[q]) <= 0.51,
          );
        }),
    );
    if (!r) return bad("known", name, `no raw result with runs ${texts}`);
    const base = p.querySelector(".d-base").getBoundingClientRect(),
      zero = (base.top + base.bottom) / 2,
      high = Math.max(...r.groups.flatMap((g) => g.runs)),
      h = px(getComputedStyle(groups[0]).height);
    const level = (v) => zero - (v / high) * h;
    r.groups.forEach((g, k) => {
      const m = [
        ...groups[k].querySelectorAll(".d-run"),
      ]
        .map(mark)
        .filter(Boolean);
      if (m.length !== g.runs.length)
        bad("every run", name, `${m.length} marks for ${g.runs.length} runs`);
      up(g.runs).forEach((v, q) => {
        if (m[q] && Math.abs(m[q].mid - level(v)) > 1.01)
          bad(
            "true distance",
            name,
            `${v} is ${(m[q].mid - level(v)).toFixed(2)} px off`,
          );
      });
      m.forEach((a) => {
        if (a.right - a.left < 2.5)
          bad("run length", name, `${(a.right - a.left).toFixed(1)} px`);
      });
      m.slice(1).forEach((a, q) => {
        const cut = a.left - m[q].right;
        if (cut < 0.5) bad("run gap", name, `${cut.toFixed(2)} px`);
      });
      facts.push({
        kind: "run",
        length: Math.min(...m.map((a) => a.right - a.left)),
        name,
        thick: m[0]?.t,
      });
    });
    const [a, b] = r.groups,
      step = p.querySelector(".d-step"),
      two = b && a.runs.length > 1 && b.runs.length > 1 && !r.parts;
    if (two) {
      const f = median(a.runs),
        t = median(b.runs),
        apart =
          Math.max(...a.runs) < Math.min(...b.runs) ||
          Math.max(...b.runs) < Math.min(...a.runs),
        holds =
          apart && Math.abs(t - f) >= (Math.abs(f) * r.rule.percent) / 100;
      const node = p.querySelector(".node"),
        rise = p.querySelector(".rise");
      if (holds !== Boolean(node))
        bad(
          "the mark follows the rule",
          name,
          `holds ${holds}, node ${Boolean(node)}`,
        );
      if (holds && step) {
        const n = node.getBoundingClientRect(),
          s = rise.getBoundingClientRect(),
          w = px(getComputedStyle(rise).borderLeftWidth);
        if (Math.abs((n.top + n.bottom) / 2 - level(t)) > 1.51)
          bad(
            "the node on the median",
            name,
            ((n.top + n.bottom) / 2 - level(t)).toFixed(2),
          );
        if (Math.abs(s.height - w - Math.abs(level(f) - level(t))) > 2.01)
          bad(
            "the step is the claim",
            name,
            `${s.height - w} for ${Math.abs(level(f) - level(t)).toFixed(1)}`,
          );
        const end = groups[0].getBoundingClientRect().right,
          start = groups[1].getBoundingClientRect().left;
        if (Math.abs((n.left + n.right) / 2 - (end + start) / 2) > 1)
          bad("the step in the gap", name, "off its middle");
      }
      if (!holds && step) {
        const s = rise.getBoundingClientRect(),
          w = px(getComputedStyle(rise).borderLeftWidth),
          want = ((Math.abs(f) * r.rule.percent) / 100 / high) * h;
        if (!apart || Math.abs(s.height - w - want) > 2.01)
          bad(
            "the short step is the rule",
            name,
            `${s.height - w} for ${want.toFixed(1)}`,
          );
      }
      if (!holds && apart && !step)
        bad("why not is drawn", name, "no short step");
    } else if (step)
      bad("the mark follows the rule", name, "a step with nothing to compare");
  });
  document.querySelectorAll(".d-row, .plot.row").forEach((p) => {
    const cells = [
        ...p.querySelectorAll(".d-group"),
      ].map((g) =>
        [
          ...g.querySelectorAll(".d-run"),
        ].map(mark),
      ),
      what = p.closest("tr").querySelector(".t-what").firstChild.data,
      r = TABLE.find((x) => x.measure === what),
      high = Math.max(...r.groups.flatMap((g) => g.runs)),
      box = p.querySelector(".d-group").getBoundingClientRect();
    r.groups.forEach((g, k) => {
      if (cells[k].length !== g.runs.length)
        bad("every run", what, `${cells[k].length}`);
      up(g.runs).forEach((v, q) => {
        const y = box.bottom - (v / high) * box.height;
        if (Math.abs(cells[k][q].mid - y) > 1.01)
          bad("true distance", what, (cells[k][q].mid - y).toFixed(2));
      });
    });
    const f = median(r.groups[0].runs),
      t = median(r.groups[1].runs),
      apart =
        Math.max(...r.groups[0].runs) < Math.min(...r.groups[1].runs) ||
        Math.max(...r.groups[1].runs) < Math.min(...r.groups[0].runs),
      holds = apart && Math.abs(t - f) >= Math.abs(f) / 10;
    if (holds !== Boolean(p.querySelector(".d-step")))
      bad("the mark follows the rule", what, `holds ${holds}`);
    if (p.querySelector(".node")) bad("one node", what, "a node in a row");
    const say = p.closest("tr").querySelector(".t-change").textContent,
      want = holds
        ? `${t < f ? "−" : "+"}${Math.abs((t / f - 1) * 100).toFixed(0)}%, ${(t < f) === (r.better === "less") ? "better" : "worse"}`
        : "not clear";
    if (say !== want) bad("the words of a row", what, `${say} for ${want}`);
  });
  document.querySelectorAll(".d-track").forEach((t) => {
    const table = t.querySelector("table"),
      name = table.getAttribute("aria-label"),
      s = SERIES.find((x) => name.startsWith(`${x.name},`)),
      top = Math.max(
        ...[
          ...t.querySelectorAll(".d-line span"),
        ].map((e) => Number(e.textContent)),
      );
    const box = t.querySelector(".d-field td").getBoundingClientRect(),
      run = [
        ...t.querySelectorAll("td.d-run"),
      ].map(mark),
      real = s.runs.filter((x) => x !== null);
    if (run.length !== real.length)
      bad("every run", name, `${run.length} for ${real.length}`);
    real.forEach((v, q) => {
      const y = box.bottom - (v / top) * box.height;
      if (run[q] && Math.abs(run[q].mid - y) > 1.01)
        bad("true distance", name, (run[q].mid - y).toFixed(2));
    });
    run.forEach((a) => {
      if (a.right - a.left < 2.5)
        bad("run length", name, (a.right - a.left).toFixed(1));
    });
    const lines = t.querySelectorAll(".d-line").length;
    if (lines > 5) bad("grid", name, `${lines} lines`);
    const col = t.getBoundingClientRect().width,
      plot = table.getBoundingClientRect().width;
    if (plot / col < 2 / 3) bad("two thirds", name, (plot / col).toFixed(2));
    facts.push({
      kind: "trend",
      length: Math.min(...run.map((a) => a.right - a.left)),
      name,
      share: Number((plot / col).toFixed(2)),
      thick: run[0].t,
    });
  });
  document.querySelectorAll(".plot-box, .d-trend").forEach((p) => {
    const list = words(p),
      runs = [
        ...p.querySelectorAll(".d-run"),
      ]
        .map(mark)
        .filter(Boolean)
        .map((a) => ({
          bottom: a.mid + a.t / 2,
          left: a.left,
          right: a.right,
          top: a.mid - a.t / 2,
        }));
    const name = p.querySelector("table")?.getAttribute("aria-label");
    list.forEach((a, i) => {
      list.slice(i + 1).forEach((b) => {
        if (a.text !== b.text && hit(a, b))
          bad("words apart", name, `${a.text} × ${b.text}`);
      });
      runs.forEach((b) => {
        if (hit(a, b)) bad("words off the runs", name, a.text);
      });
    });
    const lines = [
      ...p.querySelectorAll(".rise, .from, .to, .cap, .node"),
    ].map((e) => {
      const b = e.getBoundingClientRect();
      return {
        bottom: b.bottom,
        left: b.left,
        right: b.right,
        top: b.top,
      };
    });
    list.forEach((a) =>
      lines.forEach((b) => {
        if (
          Math.min(a.right, b.right) - Math.max(a.left, b.left) > 0.5 &&
          Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > 0.5
        )
          bad("words off the step", name, a.text);
      }),
    );
    const base = p.querySelector(".d-base");
    if (base) {
      const y = base.getBoundingClientRect().top;
      list.forEach((a) => {
        if (a.top < y - 0.5 && a.bottom > y + 0.5)
          bad("words off the zero", name, a.text);
      });
    }
    if (p.querySelector(".plot:not(.row)") && p.querySelector(".d-line"))
      bad("values or grid", name, "both");
  });
  words(document.body).forEach((a) => {
    if (a.f < LEAST - 0.01) bad("text size", a.text, `${a.f}`);
    if (a.right > innerWidth + 0.5 || a.left < -0.5)
      bad(
        "inside the page",
        a.text,
        `${a.left.toFixed()} to ${a.right.toFixed()} of ${innerWidth}`,
      );
  });
  if (document.documentElement.scrollWidth > innerWidth)
    bad(
      "no sideways scroll",
      location.pathname,
      `${document.documentElement.scrollWidth}`,
    );
  document
    .querySelectorAll(".node")
    .forEach((n) => nodes.push(n.getBoundingClientRect().top + scrollY));
  nodes.slice(1).forEach((y, i) => {
    if (ONE && y - nodes[i] < innerHeight)
      bad(
        "one node in a view",
        location.pathname,
        `${(y - nodes[i]).toFixed()} px apart`,
      );
  });
  document.querySelectorAll(".unit").forEach((u) => {
    const c = u.querySelector(".claim").getBoundingClientRect(),
      p = u.querySelector(".proof").getBoundingClientRect();
    if (Math.abs(c.bottom - p.bottom) < 3) {
      facts.push({
        claim: c.height,
        kind: "claim",
        proof: p.height,
      });
      if (Math.abs(c.height - p.height) > 1.01 && WIDE)
        bad(
          "the claim is its lines",
          u.querySelector(".claim").textContent,
          `${c.height.toFixed(1)} for ${p.height.toFixed(1)}`,
        );
    }
  });
  return JSON.stringify({
    facts,
    out,
  });
})();
