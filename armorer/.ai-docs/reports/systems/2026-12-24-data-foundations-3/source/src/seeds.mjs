// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const NB = "\u00a0";
const crit = [
  {
    name: "crit-median-text",
    page: "cases",
    swaps: [
      [
        "<b>1,291",
        "<b>1,921",
      ],
    ],
  },
  {
    name: "crit-names-swapped",
    page: "cases",
    swaps: [
      [
        'class="d-name">disko default<',
        'class="d-name">monados<',
      ],
      [
        'class="d-name">monados<',
        'class="d-name">disko default<',
        1,
      ],
    ],
  },
  {
    name: "crit-claim-number",
    page: "cases",
    swaps: [
      [
        ">+896 MiB/s<",
        ">+986 MiB/s<",
      ],
    ],
  },
  {
    name: "crit-claim-sign",
    page: "cases",
    swaps: [
      [
        ">−34%<",
        ">+34%<",
      ],
    ],
  },
  {
    name: "crit-proof-number",
    page: "cases",
    swaps: [
      [
        `1,291${NB}MiB/s with`,
        `1,921${NB}MiB/s with`,
      ],
    ],
  },
  {
    name: "crit-better-flipped",
    page: "cases",
    swaps: [
      [
        "MiB/s, more is better",
        "MiB/s, less is better",
      ],
    ],
  },
  {
    name: "crit-row-median",
    page: "table",
    swaps: [
      [
        "<b>540</b>",
        "<b>450</b>",
      ],
    ],
  },
  {
    name: "crit-row-range",
    page: "table",
    swaps: [
      [
        "484 to 564",
        "484 to 654",
      ],
    ],
  },
  {
    name: "crit-count-claim",
    page: "table",
    swaps: [
      [
        "7 of 15",
        "9 of 15",
      ],
    ],
  },
  {
    name: "crit-grid-label",
    page: "trend",
    swaps: [
      [
        "<span>200</span>",
        "<span>250</span>",
      ],
    ],
  },
  {
    name: "crit-date-label",
    page: "trend",
    swaps: [
      [
        'aria-hidden="true">18<',
        'aria-hidden="true">20<',
      ],
    ],
  },
  {
    css: ".d-run::before{border-color:#ddd!important}",
    name: "crit-run-colour",
    page: "cases",
  },
];
const words = [
  {
    name: "title-says-the-other-way",
    page: "cases",
    swaps: [
      [
        "reads a large file faster",
        "reads a large file slower",
      ],
    ],
  },
  {
    name: "condition-dropped",
    page: "cases",
    swaps: [
      [
        ", in a virtual machine. Medians",
        ". Medians",
      ],
    ],
  },
  {
    name: "one-run-of-a-mean",
    page: "cases",
    swaps: [
      [
        "Medians of 3",
        "Means of 3",
      ],
    ],
  },
  {
    name: "how-many-runs",
    page: "cases",
    swaps: [
      [
        `3${NB}runs${NB}each, lowest`,
        `5${NB}runs${NB}each, lowest`,
      ],
    ],
  },
  {
    name: "order-dropped",
    page: "cases",
    swaps: [
      [
        `each, lowest first`,
        "each",
      ],
    ],
  },
  {
    name: "reason-swapped",
    page: "cases",
    swaps: [
      [
        "the runs mix.",
        "7%, and the rule asks 10%.",
      ],
    ],
  },
  {
    name: "asked-number",
    page: "cases",
    swaps: [
      [
        "needs 10%",
        "needs 5%",
      ],
    ],
  },
  {
    name: "near-miss-rounded",
    page: "states-phone",
    swaps: [
      [
        "+9.9%",
        "+10%",
      ],
    ],
    w: 1720,
  },
  {
    name: "all-equal-number",
    page: "states-phone",
    swaps: [
      [
        `all${NB}209`,
        `all${NB}290`,
      ],
    ],
    w: 1720,
  },
  {
    name: "zero-of-pairs-dropped",
    page: "states-phone",
    swaps: [
      [
        `0${NB}ms, no difference`,
        `0${NB}ms`,
      ],
    ],
    w: 1720,
  },
  {
    name: "closer-needed",
    page: "states-phone",
    swaps: [
      [
        "−10%, needed",
        "+10%, needed",
      ],
    ],
    w: 1720,
  },
  {
    name: "missing-says-why",
    page: "states-phone",
    swaps: [
      [
        "stopped for want of memory",
        "no result",
      ],
    ],
    w: 1720,
  },
  {
    name: "trend-claim",
    page: "trend",
    swaps: [
      [
        ">−35%<",
        ">−25%<",
      ],
    ],
  },
  {
    name: "trend-title",
    page: "trend",
    swaps: [
      [
        "shrank most in September",
        "shrank most in March",
      ],
    ],
  },
  {
    name: "trend-head",
    page: "trend",
    swaps: [
      [
        `−2.52${NB}(−35%)`,
        `−5.22${NB}(−35%)`,
      ],
    ],
  },
  {
    name: "trend-rule",
    page: "trend",
    swaps: [
      [
        "the first 10 years",
        "the first 5 years",
      ],
    ],
  },
  {
    name: "row-verdict",
    page: "table",
    swaps: [
      [
        "−21%, worse",
        "−21%, better",
      ],
    ],
  },
  {
    name: "row-names",
    page: "table",
    swaps: [
      [
        "<span>monados</span>",
        "<span>disko default</span>",
      ],
    ],
  },
  {
    name: "row-unit",
    page: "table",
    swaps: [
      [
        'aria-hidden="true">MiB/s, more<',
        'aria-hidden="true">MiB/s, less<',
      ],
    ],
    w: 1024,
  },
  {
    name: "a-value-between-things",
    page: "table",
    swaps: [
      [
        "−63.8",
        "−36.8",
      ],
    ],
  },
];
const lines = [
  {
    name: "run-two-px-off",
    page: "cases",
    swaps: [
      [
        "--v:0.94648;grid",
        "--v:0.93648;grid",
      ],
    ],
  },
  {
    name: "run-missing",
    page: "cases",
    swaps: [
      [
        '<td role="cell" class="d-run last" style="--v:1;grid-column:3"><span class="d-value">1,364</span></td>',
        "",
      ],
    ],
  },
  {
    css: ".d-run::before{right:0!important;outline:0!important}",
    name: "runs-touch",
    page: "cases",
  },
  {
    css: ".plot{--thick:1px!important}",
    name: "run-thin",
    page: "cases",
  },
  {
    name: "step-half",
    page: "cases",
    swaps: [
      [
        "--p:0.2893;--q:0.94648",
        "--p:0.2893;--q:0.6179",
      ],
    ],
  },
  {
    name: "step-on-a-tie",
    page: "cases",
    swaps: [
      [
        '<p class="d-scale">0',
        '<span class="d-step up" aria-hidden="true" style="--before:3;--k:1;--p:0.9;--q:0.87;--out:0;--into:0"><i class="from"></i><i class="rise"></i><i class="to"></i></span><p class="d-scale">0',
        1,
      ],
    ],
  },
  {
    name: "node-on-a-loss-dropped",
    page: "cases",
    swaps: [
      [
        '<i class="node"></i>',
        "",
        1,
      ],
    ],
  },
  {
    css: ".node{width:28px!important;height:28px!important}",
    name: "node-large",
    page: "cases",
  },
  {
    css: ".rise{border-color:#c00!important}",
    name: "step-colour",
    page: "cases",
  },
  {
    css: ".d-base{margin-top:6px}",
    name: "zero-off",
    page: "cases",
  },
  {
    name: "asked-off",
    page: "cases",
    swaps: [
      [
        'class="d-step need down" aria-hidden="true" style="--before:3;--k:1;--p:1;--q:0.9',
        'class="d-step need down" aria-hidden="true" style="--before:3;--k:1;--p:1;--q:0.8',
      ],
    ],
  },
  {
    css: ".d-group:last-child .d-name{left:-60%!important}",
    name: "name-under-the-other",
    page: "cases",
  },
  {
    css: ".d-value.mid{margin-bottom:22px}",
    name: "value-off-its-line",
    page: "cases",
  },
  {
    name: "trend-run-off",
    page: "trend",
    swaps: [
      [
        "--v:0.3525",
        "--v:0.4025",
      ],
    ],
  },
  {
    name: "trend-step-half",
    page: "trend",
    swaps: [
      [
        "--p:0.3645;--q:0.2385",
        "--p:0.3645;--q:0.3",
      ],
    ],
  },
  {
    name: "trend-step-early",
    page: "trend",
    swaps: [
      [
        "--a:0.20833;--b:0.79167",
        "--a:0.20833;--b:0.6",
      ],
    ],
  },
  {
    css: ".d-turn .node{left:97%!important}",
    name: "trend-node-on-a-year",
    page: "trend",
  },
  {
    name: "row-step-dropped",
    page: "table",
    swaps: [
      [
        '<i class="rise"></i>',
        '<i class="rise" style="height:4px;top:auto"></i>',
      ],
    ],
  },
  {
    name: "row-run-off",
    page: "table",
    swaps: [
      [
        "--v:0.63285",
        "--v:0.73285",
      ],
    ],
  },
];
const space = [
  {
    css: ".d-scale{font-size:14px!important}",
    name: "text-small",
    page: "cases",
  },
  {
    css: ".plot{width:420px}",
    name: "phone-overflow",
    page: "cases",
    w: 390,
  },
  {
    css: ".claim{font-size:138px!important}",
    name: "claim-too-tall",
    page: "cases",
  },
  {
    css: ".t-things span{width:3ch;overflow-wrap:anywhere}",
    name: "word-broken",
    page: "table",
  },
  {
    css: ".d-name{top:0!important}",
    name: "names-on-runs",
    page: "cases",
  },
  {
    css: ".t-range{color:var(--color-text-secondary)!important}",
    name: "range-secondary",
    page: "table",
  },
  {
    css: ".d-ends{display:none!important}",
    name: "range-hidden",
    page: "cases",
    w: 390,
  },
];
const second = [
  {
    css: ".d-turn{z-index:9!important}",
    name: "second-step-over-values",
    page: "trend",
  },
  {
    css: ".d-name{color:transparent!important}",
    name: "second-name-lost",
    page: "edges-phone",
    w: 1720,
  },
  {
    css: ".unit .proof{margin-left:42px!important}",
    name: "second-gap-claim-proof",
    page: "cases",
  },
  {
    css: ".case{margin-top:17px!important}",
    name: "second-gap-sections",
    page: "cases",
  },
  {
    css: ".case{display:flex;flex-direction:column}.case .heading{order:2}",
    name: "second-title-after",
    page: "cases",
  },
  {
    css: ".d-table .plot.row{padding-bottom:0!important}",
    name: "second-run-on-rule",
    page: "table",
  },
  {
    name: "second-readme-number",
    page: "readme-light",
    swaps: [
      [
        "read: +896",
        "read: +986",
      ],
    ],
    w: 332,
  },
  {
    name: "second-source",
    page: "trend",
    swaps: [
      [
        "Fetterer, F.",
        "Someone, X.",
      ],
    ],
  },
  {
    name: "second-unit-heard",
    page: "cases",
    swaps: [
      [
        'aria-label="Large file, read, MiB/s',
        'aria-label="Large file, read, GiB/s',
      ],
    ],
  },
  {
    name: "second-condition-heard",
    page: "cases",
    swaps: [
      [
        ', with a simulated NVMe and no AES, in a virtual machine"><tbody',
        '"><tbody',
      ],
    ],
  },
  {
    heard: true,
    name: "second-table-unheard",
    page: "table",
    swaps: [
      [
        'role="table"',
        'role="table" aria-hidden="true"',
      ],
    ],
  },
];
const third = [
  {
    name: "trend-foot-says-it-holds",
    page: "trend",
    swaps: [
      [
        "Neither holds: the results of one end mix with those of the other",
        "Both hold: no result of one end passes a result of the other",
      ],
    ],
  },
  {
    name: "trend-loss-without-its-unit",
    page: "trend",
    swaps: [
      [
        `7.29 to 4.77, −2.52${NB}(−35%)`,
        "7.29 to 4.77, −35%",
      ],
    ],
  },
  {
    name: "trend-others-dropped",
    page: "trend",
    swaps: [
      [
        ` The others changed less: −1.54${NB}(−12%) in December, −1.49${NB}(−12%) in June, −1.44${NB}(−9%) in March.`,
        "",
      ],
    ],
  },
  {
    css: "figure{display:flex}",
    name: "trend-foot-beside",
    page: "trend",
  },
  {
    name: "table-step-from-what",
    page: "table",
    swaps: [
      [
        " Each step is from the NixOS default.",
        "",
      ],
    ],
  },
  {
    name: "table-verdict-of-three",
    page: "table",
    swaps: [
      [
        "1 of 6 differences holds",
        "2 of 6 differences hold",
      ],
    ],
  },
  {
    name: "table-answers-counted",
    page: "table",
    swaps: [
      [
        " The 2 with a yes or a no are not counted.",
        "",
      ],
    ],
  },
  {
    name: "readme-statistic-dropped",
    page: "readme-light",
    swaps: [
      [
        "median of 3 runs",
        "3 runs",
      ],
    ],
    w: 332,
  },
  {
    name: "level-rounded-to-a-run",
    page: "edges-phone",
    swaps: [
      [
        "<b>1.5",
        "<b>2",
      ],
    ],
    w: 1720,
  },
  {
    name: "miss-rounded-to-the-rule",
    page: "edges-phone",
    swaps: [
      [
        "+4.96 ms",
        "+5 ms",
      ],
    ],
    w: 1720,
  },
  {
    name: "guide-holds-undefined",
    page: "guides",
    swaps: [
      [
        "+896 MiB/s in the speed",
        "undefined in the speed",
      ],
    ],
    w: 1240,
  },
  {
    css: "*{text-wrap:initial!important}",
    name: "last-line-of-one-word",
    page: "cases",
    w: 320,
  },
  {
    heard: true,
    name: "value-of-a-run-unheard",
    page: "cases",
    swaps: [
      [
        "<b>1,291",
        '<b aria-hidden="true">1,291',
      ],
    ],
  },
];
export const SEEDS = [
  ...crit,
  ...words,
  ...lines,
  ...space,
  ...second,
  ...third,
];
