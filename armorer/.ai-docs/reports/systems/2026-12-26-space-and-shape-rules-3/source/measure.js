// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

globalThis.measure = (() => {
  const words = [
    "No",
    "One",
    "Two",
    "Three",
    "Four",
    "Five",
    "Six",
    "Seven",
    "Eight",
    "Nine",
  ];
  const many = (count, one, more) => `${count} ${count === 1 ? one : more}`;
  const weight = (files) =>
    files
      .reduce((total, { kb }) => total + kb, 0)
      .toLocaleString("en", {
        maximumFractionDigits: 1,
        minimumFractionDigits: 1,
      });
  const safe = (text) =>
    text.replace(/[&<>"]/g, (sign) => `&#${sign.charCodeAt(0)};`);
  const title = ({ all, found, read, wrong = "" }) => {
    if (all === 0) return "No files yet";
    if (read < all)
      return `Reading<span class="unseen"> ${many(all, "file", "files")}</span>`;
    const more = wrong ? `<span class="unseen">. ${wrong}</span>` : "";
    return found < all
      ? `${found} of\u00a0${all}<span class="unseen"> files</span>${more}`
      : `${many(all, "file", "files")}${more}`;
  };
  const reading = (read, all) => {
    if (read === 0)
      return `None of ${all} so far. Each answers once it is read.`;
    const rest =
      all - read === 1
        ? "The last one answers once it is read."
        : "Each of the others answers once it is read.";
    return `${read} of ${all} so far. ${rest}`;
  };
  const proof = (files, shown) => {
    const families = new Set(shown.map(({ family }) => family)).size;
    const origin =
      'the file of its <span class="keep">origin.<i class="node"></i></span>';
    if (shown.length < files.length)
      return `${weight(shown)} KB of ${weight(files)}. ${shown.length === 1 ? "It" : "Each"} is ${origin}`;
    return `${words[families] ?? families} ${families === 1 ? "family" : "families"}, ${weight(shown)} KB in all. ${shown.length === 1 ? "Its" : "Each"} SHA\u2011256 is that of ${origin}`;
  };
  const says = ({ files, query, read, shown, wrong }) => {
    if (files.length === 0)
      return {
        html: "Each file you add is checked against the one of its origin.",
        kind: "empty",
      };
    if (read < files.length)
      return {
        html: reading(read, files.length),
        kind: "reading",
      };
    if (wrong.length > 0)
      return {
        html:
          wrong.length === 1
            ? `${safe(wrong[0])} is not the file of its origin.`
            : `${wrong.length} files are not those of their origins.`,
        kind: "wrong",
      };
    if (shown.length === 0)
      return {
        html: `No name in the drawer holds “${safe(query)}”.`,
        kind: "none",
      };
    return {
      html: proof(files, shown),
      kind: "proof",
    };
  };
  return {
    says,
    title,
    weight,
  };
})();
