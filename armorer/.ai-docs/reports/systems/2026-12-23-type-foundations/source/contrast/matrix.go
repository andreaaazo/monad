// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

type face struct {
	Weight int
}

var lookup = []struct {
	size int
	lc   map[int]float64
}{
	{12, map[int]float64{}},
	{14, map[int]float64{400: 100, 500: 100, 600: 90, 700: 75}},
	{15, map[int]float64{400: 100, 500: 90, 600: 75, 700: 70}},
	{16, map[int]float64{400: 90, 500: 75, 600: 70, 700: 60}},
	{18, map[int]float64{400: 75, 500: 70, 600: 60, 700: 55}},
	{21, map[int]float64{400: 70, 500: 60, 600: 55, 700: 50}},
	{24, map[int]float64{400: 60, 500: 55, 600: 50, 700: 45}},
	{28, map[int]float64{400: 55, 500: 50, 600: 45, 700: 43}},
	{32, map[int]float64{400: 50, 500: 45, 600: 43, 700: 40}},
	{36, map[int]float64{400: 45, 500: 43, 600: 40, 700: 38}},
	{48, map[int]float64{400: 43, 500: 40, 600: 38, 700: 35}},
	{60, map[int]float64{400: 40, 500: 38, 600: 35, 700: 33}},
	{72, map[int]float64{400: 38, 500: 35, 600: 33, 700: 30}},
	{96, map[int]float64{400: 35, 500: 33, 600: 30, 700: 25}},
}

func needs(role string, size float64, weight int) float64 {
	row := lookup[1]
	for _, each := range lookup[1:] {
		if float64(each.size) <= size {
			row = each
		}
	}
	lc := row.lc[weight]
	switch role {
	case "body", "proof", "voice", "code", "strong", "data":
		if lc < 75 {
			lc = math.Min(lc+15, 75)
		}
	}
	return lc
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	raw, err := os.ReadFile("cmd/matrix/roles.json")
	must(err)
	var roles struct {
		Roles map[string]struct {
			Family string `json:"family"`
			Weight int    `json:"weight"`
		} `json:"roles"`
		Faces map[string]struct {
			Family string `json:"family"`
			Weight int    `json:"weight"`
		} `json:"faces"`
		Media map[string]map[string]json.RawMessage `json:"media"`
	}
	must(json.Unmarshal(raw, &roles))
	weights := map[string]int{"name": 500, "title": 500, "heading": 500, "claim-2": 500, "claim-3": 500, "claim-4": 500, "voice": 400, "body": 400, "proof": 400, "data": 400, "label": 500, "strong": 600, "code": 400}
	seen := map[string]float64{"slide": 1280.0 / 1920, "cover": 390.0 / 1200}

	document, err := dtcg.Load("tokens", "armorer.resolver.json")
	must(err)
	views := []struct{ name, theme, context string }{{"light", "light", "evidence"}, {"dark", "dark", "evidence"}, {"brand", "light", "brand"}}
	colours := map[string]map[string]oklch.RGB{}
	for _, view := range views {
		tokens, err := document.Resolve(dtcg.Input{"theme": view.theme, "context": view.context})
		must(err)
		colours[view.name] = map[string]oklch.RGB{}
		for _, token := range tokens {
			rgb, _ := oklch.ToRGB(token.Color)
			colours[view.name][token.Path] = rgb
		}
	}
	mode := os.Args[1]
	if mode == "hex" {
		for _, view := range views {
			paths := []string{}
			for path := range colours[view.name] {
				paths = append(paths, path)
			}
			sort.Strings(paths)
			for _, path := range paths {
				c := colours[view.name][path]
				fmt.Printf("%s %s #%02X%02X%02X\n", view.name, path, c[0], c[1], c[2])
			}
		}
		return
	}
	grounds := map[string][]string{
		"color.text.primary":   {"color.surface.page", "color.surface.raised", "color.surface.pressed"},
		"color.text.secondary": {"color.surface.page", "color.surface.raised", "color.surface.pressed"},
		"color.text.display":   {"color.surface.page"},
		"color.text.inverse":   {"color.surface.highlight", "color.action.primary", "color.action.primary.hover", "color.action.primary.pressed", "color.action.destructive.pressed"},
		"color.state.error":    {"color.surface.page", "color.surface.raised", "color.surface.pressed"},
		"color.state.warning":  {"color.surface.page", "color.surface.raised", "color.surface.pressed"},
		"color.state.success":  {"color.surface.page", "color.surface.raised", "color.surface.pressed"},
	}
	if mode == "pairs" {
		for _, ink := range []string{"color.text.primary", "color.text.secondary", "color.text.display", "color.text.inverse", "color.state.error", "color.state.warning", "color.state.success"} {
			for _, view := range views {
				for _, ground := range grounds[ink] {
					c, ok := colours[view.name][ground]
					if !ok {
						c = colours[view.name][ground+".$root"]
					}
					fmt.Printf("%s|%s|%s|%.1f\n", ink, view.name, ground, contrast.Lc(colours[view.name][ink], c))
				}
			}
		}
		return
	}
	inks := func(role string, size float64) []string {
		if size > 36 {
			return []string{"color.text.display"}
		}
		if role == "label" {
			return []string{"color.text.primary", "color.text.secondary", "color.text.inverse", "color.state.error", "color.state.warning", "color.state.success"}
		}
		return []string{"color.text.primary"}
	}
	rows, missed := 0, 0
	for _, medium := range []string{"window", "narrow", "sheet", "slide", "cover"} {
		names := []string{}
		for name := range roles.Media[medium] {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, role := range names {
			var value []float64
			if weights[role] == 0 || json.Unmarshal(roles.Media[medium][role], &value) != nil {
				continue
			}
			size := value[0]
			if factor := seen[medium]; factor != 0 {
				size *= factor
			}
			for _, ink := range inks(role, value[0]) {
				for _, view := range views {
					worst, at := math.Inf(1), ""
					most := 0.0
					for _, ground := range grounds[ink] {
						if (role != "label" && role != "data" && role != "heading") && ground != "color.surface.page" {
							continue
						}
						c, ok := colours[view.name][ground]
						if !ok {
							c, ok = colours[view.name][ground+".$root"]
						}
						if !ok {
							panic(ground)
						}
						lc := contrast.Lc(colours[view.name][ink], c)
						if math.Abs(lc) < math.Abs(worst) {
							worst, at = lc, ground
						}
						most = math.Max(most, math.Abs(lc))
					}
					need := needs(role, size, weights[role])
					verdict := "meets"
					if math.Abs(worst) < need {
						verdict = "MISSES"
						missed++
					}
					if size > 36 && most > 90 {
						verdict += ", OVER 90"
						missed++
					}
					rows++
					fmt.Printf("%s|%s|%.4g|%d|%s|%s|%s|%.1f|%.0f|%s\n", medium, role, size, weights[role], ink, view.name, at, worst, need, verdict)
				}
			}
		}
	}
	fmt.Println("rows", rows, "missed", missed)
}
