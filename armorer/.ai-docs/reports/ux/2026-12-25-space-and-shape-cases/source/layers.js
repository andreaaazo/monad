// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
{
  const here = document.currentScript.src;
  const [tag, file] = new URLSearchParams(location.search).has("wire")
    ? [
        '<link rel="stylesheet" href="',
        "wire.css",
      ]
    : [
        '<script src="',
        "../../../systems/2026-12-25-space-and-shape-alternatives/source/layers.js",
      ];
  document.write(
    tag +
      new URL(file, here).href +
      (file.endsWith(".css") ? '">' : '"></script>'),
  );
}
