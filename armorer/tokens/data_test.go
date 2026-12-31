// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestARunIsAThirdOfTheText(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		want := stylesOf(t, shown)["type.body"].size / 3
		if shown.medium == "cover" {
			want = math.Floor(want)
		}

		if run := pixels(lengthsOf(t, shown)["data.run.thickness"]); math.Abs(run-want) > 0.0005 {
			t.Errorf("a run in %+v is %v px, want %v", shown, run, want)
		}
	}
}

func TestMarksOfAResultAreThirdsOfARun(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)
		run := lengths["data.run.thickness"]

		for path, value := range shown.thirdsOf(run.Value) {
			want := dtcg.Dimension{Value: value, Unit: run.Unit}
			if !isNear(lengths[path], want, 0.001) {
				t.Errorf("%s in %+v is %v, want %v", path, shown, lengths[path], want)
			}
		}
	}
}

func TestASmallRunOnACoverIsUnderHalfARun(t *testing.T) {
	t.Parallel()

	lengths := lengthsOf(t, view{"light", "evidence", "cover", "full"})
	small, run := lengths["data.run-small.thickness"], lengths["data.run.thickness"]

	if small.Unit != run.Unit || small.Value >= run.Value/2 {
		t.Errorf("a small run on a cover is %v, a run %v", small, run)
	}
}

func TestHeightsOfAResultAreCountedInLines(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)
		line := lengths["space.next"]

		for path, lines := range map[string]float64{
			"data.group.gap": 1.5, "data.plot.height": 8, "data.plot-small.height": 1.5,
		} {
			want := dtcg.Dimension{Value: lines * line.Value, Unit: line.Unit}
			if shown.takes(path) && lengths[path] != want {
				t.Errorf("%s in %+v is %v, want %v", path, shown, lengths[path], want)
			}
		}
	}
}

func TestTheMarksOfAWindowAreNamed(t *testing.T) {
	t.Parallel()

	want := make([]string, 0)

	for path := range (view{medium: "wide"}).marks() {
		if strings.HasPrefix(path, "mark.") {
			want = append(want, "`"+path+"`")
		}
	}

	slices.Sort(want)

	for file, text := range map[string]string{
		"CHANGELOG.md": changelog(t), "README.md, whole": readReadme(t),
	} {
		list := regexp.MustCompile("In a window there are (`[a-z.]+`(, | and )?)+ alone").
			FindString(strings.Join(strings.Fields(text), " "))

		got := regexp.MustCompile("`[a-z.]+`").FindAllString(list, -1)
		if !slices.Equal(got, want) {
			t.Errorf("%s gives a window %q, the tokens %q", file, got, want)
		}
	}
}

func TestTheTokensOfAPageAloneAreNamed(t *testing.T) {
	t.Parallel()

	paths := slices.Sorted(maps.Keys((view{medium: "wide"}).lengths()))
	want := slices.DeleteFunc(slices.Clone(paths), func(path string) bool {
		return !isOfAPage(path)
	})

	for file, text := range map[string]string{
		"CHANGELOG.md": changelog(t), "README.md, whole": readReadme(t),
	} {
		if got := keptToAPage(text, paths); !slices.Equal(got, want) {
			t.Errorf("%s keeps %q to a page, the tokens %q", file, got, want)
		}
	}
}

func keptToAPage(text string, paths []string) []string {
	clauses := regexp.MustCompile("[.;] ").Split(strings.Join(strings.Fields(text), " "), -1)
	clauses = slices.DeleteFunc(clauses, func(clause string) bool {
		return !strings.Contains(clause, "`sheet` alone: ")
	})
	names := regexp.MustCompile("`([a-z]+\\.[a-z0-9.*-]+)`").
		FindAllStringSubmatch(strings.Join(clauses, " "), -1)
	kept := make([]string, 0, len(names))

	for _, name := range names {
		group, isGroup := strings.CutSuffix(name[1], "*")
		members := slices.DeleteFunc(slices.Clone(paths), func(path string) bool {
			return !isGroup || !strings.HasPrefix(path, group)
		})

		if len(members) == 0 {
			members = []string{name[1]}
		}

		kept = append(kept, members...)
	}

	slices.Sort(kept)

	return kept
}

func (shown view) marks() map[string]string {
	lengths := map[string]string{
		"data.group.gap": "2.625rem", "data.plot.height": "14rem",
		"data.plot-small.height": "2.625rem",
		"data.run-small.gap":     "0.0625rem", "data.run-small.thickness": "0.25rem",
		"data.run.gap": "0.125rem", "data.run.thickness": "0.375rem",
		"data.scale.thickness": "1px", "data.step.thickness": "0.125rem",
		"mark.node": "1.125rem", "mark.ring": "2px",
	}

	maps.Copy(lengths, map[string]map[string]string{
		"cover": {
			"data.run-small.gap": "3px", "data.run-small.thickness": "8px",
			"data.run.gap": "6px", "data.run.thickness": "18px", "data.scale.thickness": "3px",
		},
		"sheet": {
			"data.group.gap": "37.5px", "data.plot.height": "200px",
			"data.plot-small.height": "37.5px",
			"data.run-small.gap":     "1px", "data.run-small.thickness": "3.556px",
			"data.run.gap": "1.778px", "data.run.thickness": "5.333px",
			"data.step.thickness": "1.778px",
		},
		"slide": {
			"data.run-small.gap": "2px", "data.run-small.thickness": "8px",
			"data.run.gap": "4px", "data.run.thickness": "12px", "data.scale.thickness": "2px",
		},
	}[shown.medium])

	for _, path := range []string{"mark.node", "mark.ring"} {
		if pixels, isSigned := signedMeasures()[shown.medium][path]; isSigned {
			lengths[path] = strconv.FormatFloat(pixels, 'f', -1, 64) + "px"
		}
	}

	return lengths
}

func (shown view) thirdsOf(run float64) map[string]float64 {
	thirds := map[string]float64{
		"data.run-small.gap": run / 6, "data.run-small.thickness": run * 2 / 3,
		"data.run.gap": run / 3, "data.step.thickness": run / 3,
	}

	if shown.medium == "sheet" {
		thirds["data.run-small.gap"] = math.Ceil(run / 6)
	}

	maps.DeleteFunc(thirds, func(path string, _ float64) bool {
		return !shown.takes(path) || shown.medium == "cover" && path == "data.run-small.thickness"
	})

	return thirds
}

func (shown view) takes(path string) bool {
	return !isOfAPage(path) || shown.medium != "cover" && shown.medium != "slide"
}

func isNear(got, want dtcg.Dimension, by float64) bool {
	return got.Unit == want.Unit && math.Abs(got.Value-want.Value) < by
}

func isOfAPage(path string) bool {
	return regexp.MustCompile(`^((page|data\.(group|plot(-small)?|step))\..+|mark\.choice)$`).
		MatchString(path)
}
