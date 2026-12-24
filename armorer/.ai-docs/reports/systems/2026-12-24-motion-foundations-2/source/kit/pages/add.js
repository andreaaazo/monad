// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { came, clear, keep, ruled, stays, went } from "../../F/motion.js";
import { place } from "../motion.js";
import { say } from "../say.js";

const $ = (query) => document.querySelector(query);
const asked = new URLSearchParams(location.search);
if (asked.get("theme"))
  document.documentElement.dataset.theme = asked.get("theme");
if (asked.get("motion"))
  document.documentElement.dataset.motion = asked.get("motion");
const field = $("#commit");
const wrong = $("#wrong");
const list = $("[data-runs]");
$("form").addEventListener("submit", (event) => {
  event.preventDefault();
  clear();
  if (!/^[0-9a-f]{12}$/.test(field.value)) {
    field.setAttribute("aria-invalid", "true");
    field.setAttribute("aria-describedby", "wrong");
    wrong.hidden = false;
    came(wrong, place(wrong));
    return;
  }
  field.removeAttribute("aria-invalid");
  wrong.hidden = true;
  const row = document.createElement("li");
  row.dataset.day = "14";
  row.innerHTML =
    '<div><h3>Boot</h3><p>Passphrase of the disk on the screen</p></div><p class="when">14 December 2026<br><code></code></p>';
  row.querySelector("code").textContent = field.value;
  list.insertBefore(row, list.children[1]);
  say($("[data-status]"), {
    after: "is in the list.",
    name: "Boot",
    near: [
      row.previousElementSibling,
      row.nextElementSibling,
    ],
    of: (item) => item.querySelector("h3").textContent,
  });
  came(row, ruled(row));
});
$("[data-note]").addEventListener("click", ({ currentTarget }) => {
  const panel = $("#where");
  clear();
  const was = keep(place(panel));
  panel.hidden = !panel.hidden;
  currentTarget.setAttribute("aria-expanded", !panel.hidden);
  if (panel.hidden) went(panel, was);
  else stays(panel);
});
const menu = $("[role=menu]");
$("[data-sort]").addEventListener("click", ({ currentTarget }) => {
  menu.hidden = !menu.hidden;
  currentTarget.setAttribute("aria-expanded", !menu.hidden);
});
$("[data-first]").addEventListener("click", () => {
  clear();
  list.append(
    ...[
      ...list.children,
    ].sort((a, b) => b.dataset.day - a.dataset.day),
  );
  menu.hidden = true;
  $("[data-sort]").textContent = "Order: newest first";
});
document.documentElement.dataset.ready = "";
