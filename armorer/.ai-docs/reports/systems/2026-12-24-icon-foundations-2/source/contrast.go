// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"math"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const target = 45

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	document, err := dtcg.Load("tokens", "armorer.resolver.json")
	must(err)
	surfaces := []string{"color.surface.page", "color.surface.raised", "color.surface.pressed"}
	pairs := []struct {
		ink     string
		grounds []string
	}{
		{"color.text.primary", surfaces},
		{"color.text.secondary", surfaces},
		{"color.state.error", surfaces},
		{"color.state.warning", surfaces},
		{"color.state.success", surfaces},
		{"color.state.info", surfaces},
		{"color.text.disabled", surfaces},
		{"color.text.inverse", []string{"color.action.primary", "color.action.primary.hover", "color.action.primary.pressed", "color.action.destructive.pressed", "color.surface.highlight"}},
	}
	seen := map[string]bool{}
	lowest := math.Inf(1)
	missed := 0
	for _, theme := range []string{"light", "dark"} {
		for _, context := range []string{"evidence", "product"} {
			tokens, err := document.Resolve(dtcg.Input{"theme": theme, "context": context})
			must(err)
			colours := map[string]oklch.RGB{}
			for _, token := range tokens {
				rgb, _ := oklch.ToRGB(token.Color)
				colours[token.Path] = rgb
			}
			find := func(path string) (oklch.RGB, bool) {
				if c, ok := colours[path]; ok {
					return c, true
				}
				c, ok := colours[path+".$root"]
				return c, ok
			}
			for _, pair := range pairs {
				ink, ok := find(pair.ink)
				if !ok {
					fmt.Printf("absent|%s|%s|%s\n", theme, context, pair.ink)
					continue
				}
				for _, ground := range pair.grounds {
					c, ok := find(ground)
					if !ok {
						fmt.Printf("absent|%s|%s|%s\n", theme, context, ground)
						continue
					}
					lc := contrast.Lc(ink, c)
					row := fmt.Sprintf("%s|%s on %s|%.1f", theme, pair.ink, ground, lc)
					if seen[row] {
						continue
					}
					seen[row] = true
					lowest = min(lowest, math.Abs(lc))
					if math.Abs(lc) < target {
						missed++
					}
					fmt.Println(row)
				}
			}
		}
	}
	fmt.Printf("%d different pairs, %d under Lc %d, the lowest %.1f\n", len(seen), missed, target, lowest)
}
