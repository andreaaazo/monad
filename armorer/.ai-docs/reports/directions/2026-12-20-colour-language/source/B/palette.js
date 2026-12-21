// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
window.PALETTE = {
  brand: {
    "brand/accent": {
      hex: "#BF8557",
      name: "Resonance Ember",
      oklch: [
        0.664587963,
        0.094639557,
        58.81,
      ],
      share_of_srgb_max_chroma: 0.6,
    },
    "brand/paper": {
      hex: "#FEFCFF",
      name: "Paper White",
      oklch: [
        0.9934,
        0.00448,
        314.81,
      ],
      share_of_srgb_max_chroma: 1,
    },
    "brand/primary": {
      hex: "#B184FF",
      name: "Signal Violet",
      oklch: [
        0.709587963,
        0.176901996,
        298.81,
      ],
      share_of_srgb_max_chroma: 1,
    },
    "brand/secondary": {
      hex: "#7883B2",
      name: "Flux Blue",
      oklch: [
        0.619587963,
        0.072021312,
        273.81,
      ],
      share_of_srgb_max_chroma: 0.35,
    },
    "brand/void": {
      hex: "#030306",
      name: "Void Black",
      oklch: [
        0.1015,
        0.0087,
        273.81,
      ],
      share_of_srgb_max_chroma: 0.135,
    },
  },
  explore: {
    "paper/P1": {
      hex: "#FEFCFF",
      label: "Paper White itself",
      oklch: [
        0.9934,
        0.00448,
        314.81,
      ],
      share_of_srgb_max_chroma: 1,
    },
    "paper/P2": {
      hex: "#F7F6FA",
      label: "L 0.975, violet hue",
      oklch: [
        0.975,
        0.006,
        298.81,
      ],
      share_of_srgb_max_chroma: 0.441,
    },
    "paper/P3": {
      hex: "#F3F1F7",
      label: "L 0.962, violet hue",
      oklch: [
        0.962,
        0.008,
        298.81,
      ],
      share_of_srgb_max_chroma: 0.384,
    },
    "paper/P4": {
      hex: "#F1F2F8",
      label: "L 0.962, Void hue",
      oklch: [
        0.962,
        0.008,
        273.81,
      ],
      share_of_srgb_max_chroma: 0.446,
    },
    "paper/P5": {
      hex: "#F4F1F6",
      label: "L 0.962, drift hue",
      oklch: [
        0.962,
        0.007,
        313.4,
      ],
      share_of_srgb_max_chroma: 0.275,
    },
    "paper/P6": {
      hex: "#EFEDF4",
      label: "L 0.950, violet hue",
      oklch: [
        0.95,
        0.01,
        298.81,
      ],
      share_of_srgb_max_chroma: 0.363,
    },
    "paper/P7": {
      hex: "#EAE8F1",
      label: "L 0.935, violet hue",
      oklch: [
        0.935,
        0.012,
        298.81,
      ],
      share_of_srgb_max_chroma: 0.333,
    },
    "paper/P8": {
      hex: "#F4F0FD",
      label: "L 0.962, tinted",
      oklch: [
        0.962,
        0.018,
        298.81,
      ],
      share_of_srgb_max_chroma: 0.865,
    },
    "rule/neutral": {
      hex: "#817F87",
      label: "neutral hairline instead of Flux",
      oklch: [
        0.6,
        0.012,
        296,
      ],
      share_of_srgb_max_chroma: 0.048,
    },
    "sheet/ground": {
      hex: "#FEFCFF",
      label: "ground of the wide sheet",
      oklch: [
        0.9934,
        0.00448,
        314.81,
      ],
      share_of_srgb_max_chroma: 1,
    },
  },
  gamut: "sRGB",
  neutral_hue_rule:
    "Neutrals are derived from the two endpoints, Void Black (L 0.1015, H 273.81) and Paper White (L 0.9934, H 314.81): H drifts with L, H = 273.81 + 41 × (L − 0.1015) / 0.8919, rounded to 0.1; C tapers toward both ends.",
  route: "B · Paper and hairline",
  themes: {
    dark: {
      "action/destructive": {
        hex: "#EABFB9",
        oklch: [
          0.84,
          0.05,
          27,
        ],
        share_of_srgb_max_chroma: 0.568,
        use: "destructive fill, only when pressed or inside a confirmation; at rest a destructive action is ink with a state/error edge and icon",
      },
      "action/primary": {
        derived: "neutral hue rule",
        hex: "#EFEEF0",
        oklch: [
          0.95,
          0.004,
          312.8,
        ],
        share_of_srgb_max_chroma: 0.12,
        use: "primary action fill: light ink",
      },
      "action/primary-hover": {
        derived: "neutral hue rule",
        hex: "#DFDDE1",
        oklch: [
          0.9,
          0.006,
          310.5,
        ],
        share_of_srgb_max_chroma: 0.091,
        use: "primary action, hover",
      },
      "action/primary-pressed": {
        derived: "neutral hue rule",
        hex: "#D2D0D4",
        oklch: [
          0.86,
          0.007,
          308.7,
        ],
        share_of_srgb_max_chroma: 0.077,
        use: "primary action, pressed",
      },
      "border/control": {
        derived: "neutral hue rule",
        hex: "#9F9DA4",
        oklch: [
          0.7,
          0.01,
          301.3,
        ],
        share_of_srgb_max_chroma: 0.053,
        use: "neutral edges: controls, list rows and table rules",
      },
      "border/hairline": {
        hex: "#9AA3C5",
        oklch: [
          0.72,
          0.05,
          273.81,
        ],
        share_of_srgb_max_chroma: 0.343,
        use: "Evidence structure only: Flux Blue lifted to L 0.72 at its own share of the sRGB maximum",
      },
      "data/series-1": {
        derived: "neutral hue rule",
        hex: "#9F9DA4",
        oklch: [
          0.7,
          0.01,
          301.3,
        ],
        share_of_srgb_max_chroma: 0.053,
        use: "the first data series: ink, dimmer than text",
      },
      "focus/ring": {
        derived: "neutral hue rule",
        hex: "#EFEEF0",
        oklch: [
          0.95,
          0.004,
          312.8,
        ],
        share_of_srgb_max_chroma: 0.12,
        use: "focus: 2 px light ink ring, 2 px offset",
      },
      "mark/node": {
        hex: "#B184FF",
        oklch: [
          0.709587963,
          0.176901996,
          298.81,
        ],
        share_of_srgb_max_chroma: 1,
        use: "the one node: Signal Violet as it is",
      },
      "mark/ring": {
        derived: "neutral hue rule",
        hex: "#121319",
        oklch: [
          0.19,
          0.012,
          277.9,
        ],
        share_of_srgb_max_chroma: 0.103,
        use: "on carbon the ground itself holds the node",
      },
      "state/error": {
        hex: "#EABFB9",
        oklch: [
          0.84,
          0.05,
          27,
        ],
        share_of_srgb_max_chroma: 0.568,
        use: "error ink: icon, word, edge",
      },
      "state/info": {
        derived: "neutral hue rule",
        hex: "#EFEEF0",
        oklch: [
          0.95,
          0.004,
          312.8,
        ],
        share_of_srgb_max_chroma: 0.12,
        use: "information is ink: icon and word",
      },
      "state/success": {
        hex: "#ADD7B5",
        oklch: [
          0.84,
          0.065,
          150,
        ],
        share_of_srgb_max_chroma: 0.281,
        use: "success ink: icon and word",
      },
      "state/warning": {
        hex: "#DAC9A6",
        oklch: [
          0.84,
          0.05,
          85,
        ],
        share_of_srgb_max_chroma: 0.29,
        use: "warning ink: icon and word",
      },
      "surface/page": {
        derived: "neutral hue rule",
        hex: "#121319",
        oklch: [
          0.19,
          0.012,
          277.9,
        ],
        share_of_srgb_max_chroma: 0.103,
        use: "the reading surface: carbon, above Void",
      },
      "surface/pressed": {
        derived: "neutral hue rule",
        hex: "#0B0C11",
        oklch: [
          0.155,
          0.011,
          276.3,
        ],
        share_of_srgb_max_chroma: 0.114,
        use: "a control or row while pressed",
      },
      "surface/raised": {
        derived: "neutral hue rule",
        hex: "#1D1D24",
        oklch: [
          0.235,
          0.013,
          279.9,
        ],
        share_of_srgb_max_chroma: 0.091,
        use: "faces of controls, hover and selected rows, the plate of a figure",
      },
      "surface/void": {
        hex: "#030306",
        oklch: [
          0.1015,
          0.0087,
          273.81,
        ],
        share_of_srgb_max_chroma: 0.135,
        use: "the ground of brand moments and covers: Void Black, never an automatic surface",
      },
      "text/disabled": {
        derived: "neutral hue rule",
        hex: "#D2D0D4",
        oklch: [
          0.86,
          0.007,
          308.7,
        ],
        share_of_srgb_max_chroma: 0.077,
        use: "disabled labels: the value of text/secondary, since Gold keeps disabled text legible; the dashed edge, the missing fill and the word carry the state",
      },
      "text/display": {
        derived: "neutral hue rule",
        hex: "#D2D0D4",
        oklch: [
          0.86,
          0.007,
          308.7,
        ],
        share_of_srgb_max_chroma: 0.077,
        use: "ink for text above 36 px, held at or under Lc 90; the value of text/secondary",
      },
      "text/inverse": {
        derived: "neutral hue rule",
        hex: "#121319",
        oklch: [
          0.19,
          0.012,
          277.9,
        ],
        share_of_srgb_max_chroma: 0.103,
        use: "labels on light ink and on state fills",
      },
      "text/primary": {
        derived: "neutral hue rule",
        hex: "#EFEEF0",
        oklch: [
          0.95,
          0.004,
          312.8,
        ],
        share_of_srgb_max_chroma: 0.12,
        use: "ink: body, data, labels, the result",
      },
      "text/secondary": {
        derived: "neutral hue rule",
        hex: "#D2D0D4",
        oklch: [
          0.86,
          0.007,
          308.7,
        ],
        share_of_srgb_max_chroma: 0.077,
        use: "secondary ink, 16 px at 500 or larger",
      },
    },
    light: {
      "action/destructive": {
        hex: "#773731",
        oklch: [
          0.42,
          0.09,
          27,
        ],
        share_of_srgb_max_chroma: 0.526,
        use: "destructive fill, only when pressed or inside a confirmation; at rest a destructive action is ink with a state/error edge and icon",
      },
      "action/primary": {
        derived: "neutral hue rule",
        hex: "#14151C",
        oklch: [
          0.2,
          0.014,
          278.3,
        ],
        share_of_srgb_max_chroma: 0.114,
        use: "primary action fill: ink",
      },
      "action/primary-hover": {
        derived: "neutral hue rule",
        hex: "#2C2D36",
        oklch: [
          0.3,
          0.017,
          282.9,
        ],
        share_of_srgb_max_chroma: 0.096,
        use: "primary action, hover",
      },
      "action/primary-pressed": {
        derived: "neutral hue rule",
        hex: "#06070C",
        oklch: [
          0.13,
          0.011,
          275.1,
        ],
        share_of_srgb_max_chroma: 0.135,
        use: "primary action, pressed",
      },
      "border/control": {
        derived: "neutral hue rule",
        hex: "#817F88",
        oklch: [
          0.6,
          0.014,
          296.7,
        ],
        share_of_srgb_max_chroma: 0.056,
        use: "neutral edges: controls, list rows and table rules, at the weight of the Flux rules",
      },
      "border/hairline": {
        hex: "#7883B2",
        oklch: [
          0.619587963,
          0.072021312,
          273.81,
        ],
        share_of_srgb_max_chroma: 0.35,
        use: "Evidence structure only: section rules, the grid, chart axes; Flux Blue as it is",
      },
      "data/series-1": {
        derived: "neutral hue rule",
        hex: "#4C4C57",
        oklch: [
          0.42,
          0.019,
          288.5,
        ],
        share_of_srgb_max_chroma: 0.079,
        use: "the first data series: ink, lighter than text",
      },
      "focus/ring": {
        derived: "neutral hue rule",
        hex: "#14151C",
        oklch: [
          0.2,
          0.014,
          278.3,
        ],
        share_of_srgb_max_chroma: 0.114,
        use: "focus: 2 px ink ring, 2 px offset",
      },
      "mark/node": {
        hex: "#B184FF",
        oklch: [
          0.709587963,
          0.176901996,
          298.81,
        ],
        share_of_srgb_max_chroma: 1,
        use: "the one node: Signal Violet as it is",
      },
      "mark/ring": {
        derived: "neutral hue rule",
        hex: "#14151C",
        oklch: [
          0.2,
          0.014,
          278.3,
        ],
        share_of_srgb_max_chroma: 0.114,
        use: "the ink ring that holds the node on paper",
      },
      "state/error": {
        hex: "#8A423B",
        oklch: [
          0.47,
          0.1,
          27,
        ],
        share_of_srgb_max_chroma: 0.522,
        use: "error ink: icon, word, edge",
      },
      "state/info": {
        derived: "neutral hue rule",
        hex: "#14151C",
        oklch: [
          0.2,
          0.014,
          278.3,
        ],
        share_of_srgb_max_chroma: 0.114,
        use: "information is ink: icon and word",
      },
      "state/success": {
        hex: "#3D6646",
        oklch: [
          0.47,
          0.07,
          150,
        ],
        share_of_srgb_max_chroma: 0.541,
        use: "success ink: icon and word",
      },
      "state/warning": {
        hex: "#725D38",
        oklch: [
          0.49,
          0.06,
          80,
        ],
        share_of_srgb_max_chroma: 0.591,
        use: "warning ink: icon and word",
      },
      "surface/page": {
        derived: "neutral hue rule",
        hex: "#F4F1F6",
        oklch: [
          0.962,
          0.007,
          313.4,
        ],
        share_of_srgb_max_chroma: 0.275,
        use: "the reading surface, under all body text: one step under Paper White",
      },
      "surface/pressed": {
        derived: "neutral hue rule",
        hex: "#EBE8EE",
        oklch: [
          0.935,
          0.009,
          312.1,
        ],
        share_of_srgb_max_chroma: 0.209,
        use: "a control or row while pressed",
      },
      "surface/raised": {
        hex: "#FEFCFF",
        oklch: [
          0.9934,
          0.00448,
          314.81,
        ],
        share_of_srgb_max_chroma: 1,
        use: "the brightest element: faces of controls, hover and selected rows, the plate of a figure; never under body text",
      },
      "surface/void": {
        hex: "#030306",
        oklch: [
          0.1015,
          0.0087,
          273.81,
        ],
        share_of_srgb_max_chroma: 0.135,
        use: "the ground of brand moments and covers: Void Black, never an automatic surface",
      },
      "text/disabled": {
        derived: "neutral hue rule",
        hex: "#41414C",
        oklch: [
          0.38,
          0.019,
          286.6,
        ],
        share_of_srgb_max_chroma: 0.086,
        use: "disabled labels: the value of text/secondary, since Gold keeps disabled text legible; the dashed edge, the missing fill and the word carry the state",
      },
      "text/display": {
        derived: "neutral hue rule",
        hex: "#41414C",
        oklch: [
          0.38,
          0.019,
          286.6,
        ],
        share_of_srgb_max_chroma: 0.086,
        use: "ink for text above 36 px, held at or under Lc 90; the value of text/secondary",
      },
      "text/inverse": {
        hex: "#FEFCFF",
        oklch: [
          0.9934,
          0.00448,
          314.81,
        ],
        share_of_srgb_max_chroma: 1,
        use: "labels on ink and on state fills",
      },
      "text/primary": {
        derived: "neutral hue rule",
        hex: "#14151C",
        oklch: [
          0.2,
          0.014,
          278.3,
        ],
        share_of_srgb_max_chroma: 0.114,
        use: "ink: body, data, labels, the result",
      },
      "text/secondary": {
        derived: "neutral hue rule",
        hex: "#41414C",
        oklch: [
          0.38,
          0.019,
          286.6,
        ],
        share_of_srgb_max_chroma: 0.086,
        use: "secondary ink, 16 px at 500 or larger",
      },
    },
  },
};
