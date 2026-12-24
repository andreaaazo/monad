// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { curve } from "./curve.js";

const arrives = curve("curve-arrives");
for (const trace of document.querySelectorAll("[data-trace]")) {
  const [was, is, instants] = [
    "was",
    "is",
    "instants",
  ].map((name) => Number(trace.dataset[name]));
  for (let instant = 0; instant < instants; instant++) {
    const line = document.createElement("i");
    const time = was - (was - is) * arrives(instant / instants);
    line.style.top = `calc(var(--second) * ${time})`;
    trace.append(line);
  }
}
