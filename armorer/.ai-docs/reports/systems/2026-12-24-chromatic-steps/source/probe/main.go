// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main gives the HEX, the gamut, the vividness limit and the contrast of the colors of a trial.
package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

type asked struct {
	Colors map[string][3]float64 `json:"colors"`
	Pairs  [][2]string           `json:"pairs"`
	Limits [][2]float64          `json:"limits"`
}

type pair struct {
	Shape  string  `json:"shape"`
	Ground string  `json:"ground"`
	Lc     float64 `json:"lc"`
}

func main() {
	var in asked
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		log.Fatalln(err)
	}

	hex, shown := map[string]string{}, map[string]oklch.RGB{}
	outside := []string{}

	for name, c := range in.Colors {
		color := dtcg.Color{Lightness: c[0], Chroma: c[1], Hue: c[2]}
		rgb, inside := oklch.ToRGB(color)
		if !inside {
			outside = append(outside, name)
			continue
		}
		hex[name], shown[name] = rgb.Hex(), rgb
	}

	pairs := []pair{}
	for _, p := range in.Pairs {
		pairs = append(pairs, pair{p[0], p[1], contrast.Lc(shown[p[0]], shown[p[1]])})
	}

	limits := []float64{}
	for _, l := range in.Limits {
		low, high := 0.0, 0.5
		for range 50 {
			middle := (low + high) / 2
			if oklch.InSRGB(dtcg.Color{Lightness: l[0], Chroma: middle, Hue: l[1]}) {
				low = middle
			} else {
				high = middle
			}
		}
		limits = append(limits, low)
	}

	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hex": hex, "outside": outside, "pairs": pairs, "limits": limits,
	}); err != nil {
		log.Fatalln(err)
	}
}
