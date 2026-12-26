// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const pick = {
    "app.diagrams.net": ".geDiagramContainer",
    "cloudscape.design": "main *",
    "devdocs.io": "._content",
    "excalidraw.com": "canvas",
    "github.com": '[class*="PageLayout-Content-"]',
    "gitlab.com": "main",
    "godbolt.org": ".lm_root",
    "play.grafana.org": "main *",
    "ui5.sap.com": ".sapMShellCentralBox",
    "vscode.dev": ".gettingStartedCategoriesContainer",
    "www.desmos.com": ".dcg-graph-outer",
    "www.openstreetmap.org": "#map",
  }[location.hostname];
  const most = pick === "main *" ? 0.95 * innerWidth : innerWidth + 1;
  const [box] = [
    ...document.querySelectorAll(pick),
  ]
    .map((e) => e.getBoundingClientRect())
    .filter((r) => r.height > 200 && r.width <= most)
    .sort((a, b) => b.width - a.width);
  return {
    from: Math.round(box.left),
    selector: pick,
    to: Math.round(box.right),
    width: Math.round(box.width),
  };
})();
