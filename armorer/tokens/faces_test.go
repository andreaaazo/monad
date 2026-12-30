// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names are the executable specification.
package tokens

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const fontsOfAPage = "## Fonts"

type pageFace struct {
	family             string
	lightest, heaviest int
}

func TestEachFamilyHasItsFaceAndItsSubstitute(t *testing.T) {
	t.Parallel()

	got := make([]string, 0)
	for _, face := range pageFaces(t) {
		got = append(got, face.family)
	}

	want := slices.Concat(familyNames(t, 0), familyNames(t, 1))
	slices.Sort(want)
	slices.Sort(got)

	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("fonts.css gives a page the families %q, the tokens name %q", got, want)
	}
}

func TestEachStyleHasAFaceOfItsWeight(t *testing.T) {
	t.Parallel()

	faces := pageFaces(t)

	for style, face := range styledFaces(t) {
		if !slices.ContainsFunc(faces, func(one pageFace) bool {
			return one.draws(face.family, face.lightest)
		}) {
			t.Errorf("%s: fonts.css has no %s of weight %d, so a browser draws another",
				style, face.family, face.lightest)
		}
	}
}

func TestAFaceDrawsTheWeightsItDeclares(t *testing.T) {
	t.Parallel()

	face := pageFace{family: "Inter", lightest: 200, heaviest: 500}

	for weight, want := range map[int]bool{199: false, 200: true, 500: true, 501: false} {
		if got := face.draws("Inter", weight); got != want {
			t.Errorf("a face from 200 to 500 draws %d: %t, want %t", weight, got, want)
		}
	}

	if face.draws("Barlow", 400) {
		t.Error("a face of Inter draws Barlow")
	}
}

func TestReadersOfAPageAreToldAFamilyOfTheTokens(t *testing.T) {
	t.Parallel()

	written := make([]string, 0)

	for _, token := range resolve(t, nil) {
		if family, isFamily := token.Value.(dtcg.FontFamily); isFamily {
			last := len(family) - 1
			written = append(written, `"`+strings.Join(family[:last], `", "`)+`", `+family[last])
		}
	}

	told := attributesIn(webPageSection(t, fontsOfAPage), "`font-family: ([^`]+)`")
	if len(told) == 0 {
		t.Error("docs/web.md shows a page no family whole")
	}

	for _, family := range told {
		if !slices.Contains(written, family) {
			t.Errorf("docs/web.md shows a page the family %s, the tokens write %q", family, written)
		}
	}
}

func TestThePageCheckAsksForEachFaceOfAStyle(t *testing.T) {
	t.Parallel()

	words := regexp.MustCompile(`["'](?:(\d+) )?1em "?([^"']+)`).
		FindAllStringSubmatch(webPageSection(t, fontsOfAPage), -1)
	asked := make([]pageFace, 0, len(words))

	for _, found := range words {
		weight := readWeight(t, cmp.Or(found[1], "400"))
		asked = append(asked, pageFace{family: found[2], lightest: weight, heaviest: weight})
	}

	styled := slices.Collect(maps.Values(styledFaces(t)))

	for _, face := range asked {
		if !slices.Contains(styled, face) {
			t.Errorf("docs/web.md has a page ask for %s of weight %d, which no style takes",
				face.family, face.lightest)
		}
	}

	for _, face := range pageFaces(t) {
		draws := func(one pageFace) bool { return face.draws(one.family, one.lightest) }
		if slices.ContainsFunc(styled, draws) && !slices.ContainsFunc(asked, draws) {
			t.Errorf("docs/web.md has no page ask for the %s that styles take", face.family)
		}
	}
}

func TestReadersOfTheFacesAreToldTheirNames(t *testing.T) {
	t.Parallel()

	substitutes := familyNames(t, 1)
	told := webPageSection(t, fontsOfAPage)

	for place, words := range map[string]string{
		"CHANGELOG.md":             itemOf(t, changelog(t), "The faces of the text"),
		"docs/web.md, its section": told,
	} {
		if got := attributesIn(words, "`([^`]* fallback)`"); !slices.Equal(got, substitutes) {
			t.Errorf("%s names the substitutes %q, want %q", place, got, substitutes)
		}

		if !strings.Contains(words, "`fonts/fonts.css`") {
			t.Errorf("%s does not say which file gives a page its faces", place)
		}
	}

	want := make([]string, 0)

	for _, face := range pageFaces(t) {
		if face.lightest == face.heaviest && !slices.Contains(substitutes, face.family) {
			want = append(want, face.family+" at weight "+strconv.Itoa(face.lightest))
		}
	}

	got := attributesIn(told, `([A-Z][A-Za-z ]* at weight \d+) alone`)
	if !slices.Equal(got, want) {
		t.Errorf("docs/web.md gives one weight to %q, fonts.css to %q", got, want)
	}
}

func TestReadersWithNoPageAreToldWhichNamesToLeaveOut(t *testing.T) {
	t.Parallel()

	ending := regexp.MustCompile("names that end in `([^`]+)`").
		FindStringSubmatch(itemOf(t, readReadme(t), "A program that finds a font"))
	if len(ending) == 0 {
		t.Fatal("README.md does not say how the names to leave out end")
	}

	named := slices.Concat(familyNames(t, 0), familyNames(t, 1))
	named = slices.DeleteFunc(named, func(name string) bool {
		return !strings.HasSuffix(name, ending[1])
	})

	if want := familyNames(t, 1); !slices.Equal(named, want) {
		t.Errorf("README.md tells a program to leave out %q, want %q", named, want)
	}
}

func (face pageFace) draws(family string, weight int) bool {
	return face.family == family && face.lightest <= weight && weight <= face.heaviest
}

func familyNames(t *testing.T, place int) []string {
	t.Helper()

	names := make([]string, 0)

	for _, token := range resolve(t, nil) {
		family, isFamily := token.Value.(dtcg.FontFamily)
		if !isFamily {
			continue
		}

		if len(family) != 3 {
			t.Fatalf("%s is %q, want a face, its substitute and a generic one", token.Path, family)
		}

		names = append(names, family[place])
	}

	return names
}

func pageFaces(t *testing.T) []pageFace {
	t.Helper()

	content, err := os.ReadFile("../fonts/fonts.css")
	if err != nil {
		t.Fatal(err)
	}

	rule := regexp.MustCompile(
		`font-family: "([^"]*)";(?:\s+font-weight: (\d+)(?: (\d+))?;)?`,
	)
	rules := rule.FindAllStringSubmatch(string(content), -1)
	faces := make([]pageFace, 0, len(rules))

	for _, found := range rules {
		face := pageFace{family: found[1], lightest: 400, heaviest: 400}

		if found[2] != "" {
			face.lightest = readWeight(t, found[2])
			face.heaviest = readWeight(t, cmp.Or(found[3], found[2]))
		}

		faces = append(faces, face)
	}

	return faces
}

func readWeight(t *testing.T, digits string) int {
	t.Helper()

	weight, err := strconv.Atoi(digits)
	if err != nil {
		t.Fatal(err)
	}

	return weight
}

func styledFaces(t *testing.T) map[string]pageFace {
	t.Helper()

	styled := make(map[string]pageFace)

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			if style, isStyle := token.Value.(dtcg.Typography); isStyle {
				weight := int(style.FontWeight)
				styled[fmt.Sprintf("%s in %+v", token.Path, shown)] = pageFace{
					family: style.FontFamily[0], lightest: weight, heaviest: weight,
				}
			}
		}
	}

	return styled
}
