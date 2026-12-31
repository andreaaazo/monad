// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names are the executable specification.
package docs

import (
	"fmt"
	"maps"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
	"github.com/andreaaazo/monad/armorer/internal/result"
)

const (
	colorPage  = "colour.md"
	decisions  = "../tokens"
	folder     = "docs"
	listName   = "../tokens/generated/roles.md"
	motionPage = "motion.md"
	pairsFile  = "../tokens/contrast.json"
	paperLayer = "armorer.paper"
	rootOf     = ".$root"
	sheetName  = "../tokens/generated/armorer.css"
	spacePage  = "space.md"
	structure  = "color.border.structure"
	typePage   = "type.md"
)

func TestTheReadmeLeadsToEachPage(t *testing.T) {
	t.Parallel()

	section := regexp.MustCompile(`(?s)### Open the page of what you make\n.*?\n#`).
		FindString(read(t, index))
	rows := strings.Join(regexp.MustCompile(`(?m)^\| .*$`).FindAllString(section, -1), "\n")

	for name := range pages(t) {
		if link := "](" + path.Join(folder, name) + ")"; !strings.Contains(rows, link) {
			t.Errorf("the table of README.md does not lead to %s", name)
		}
	}
}

func TestPagesLinkToWhatIsThere(t *testing.T) {
	t.Parallel()

	leading := pages(t)
	leading[index] = read(t, index)

	for name, page := range leading {
		links := link().FindAllStringSubmatch(page, -1)
		if len(links) == 0 {
			t.Errorf("%s leads nowhere", name)
		}

		for _, found := range links {
			follow(t, name, found[2])
			showsItsTarget(t, name, found[1], found[2])
		}

		if rest := code().ReplaceAllString(prose(page), ""); strings.ContainsAny(rest, "[]") {
			t.Errorf("%s has a link that is no [words](path)", name)
		}
	}
}

func TestPagesNameTokensThatAreThere(t *testing.T) {
	t.Parallel()

	others := []string{
		"armorer.css", paperLayer, "org.freedesktop.appearance", "org.gnome.desktop.interface",
	}
	paths := pathsOf(t)

	for name, page := range pages(t) {
		named := slices.DeleteFunc(namesIn(prose(page)), isClassOrValue)
		if len(named) == 0 {
			t.Errorf("%s names no token", name)
		}

		for _, token := range named {
			if !slices.Contains(others, token) && !paths[strings.TrimSuffix(token, ".")] {
				t.Errorf("%s names %s, which is no token", name, token)
			}
		}
	}
}

func TestPagesNameClassesThatAreThere(t *testing.T) {
	t.Parallel()

	sheet := read(t, sheetName)

	for name, page := range pages(t) {
		held := classesIn(strings.Join(block().FindAllString(page, -1), "") + sheet)

		for _, class := range namesIn(prose(page)) {
			if strings.HasPrefix(class, ".") && !slices.Contains(held, class) {
				t.Errorf("%s names %s, a class of none of its rules nor of the sheet", name, class)
			}
		}
	}
}

func TestThePageOfColorPutsEachColorOfTheBrandWhereTheRolesDo(t *testing.T) {
	t.Parallel()

	got := make(map[string]string)

	for _, row := range regexp.MustCompile(`(?m)^\| ([A-Z][a-z]+ [A-Z][a-z]+)[^|]*\|([^|]*)\|`).
		FindAllStringSubmatch(pages(t)[colorPage], -1) {
		stands := strings.Replace(row[2], ", inside `color.mark.ring`", "", 1)
		got[row[1]] = strings.Join(namesIn(stands), " ")
	}

	want := map[string]string{
		"Signal Violet":   rolesIn(t, "primitive.brand.primary"),
		"Flux Blue":       rolesIn(t, "primitive.brand.secondary"),
		"Resonance Ember": rolesIn(t, "primitive.brand.accent"),
	}
	if !maps.Equal(got, want) {
		t.Errorf("%s puts the colors of the brand in %q, the roles in %q", colorPage, got, want)
	}
}

func TestThePageOfColorGivesItsLimits(t *testing.T) {
	t.Parallel()

	pairs, err := contrast.ReadPairs([]byte(read(t, pairsFile)))
	if err != nil {
		t.Fatal(err)
	}

	const behindADialog = 30

	said := regexp.MustCompile(`Lc [0-9.]+`).FindAllString(pages(t)[colorPage], -1)

	want := make([]string, 0, len(said))
	for _, limit := range []float64{
		pairs.Nontext, pairs.Dim.Least, pairs.Dim.Most, behindADialog,
	} {
		want = append(want, "Lc "+strconv.FormatFloat(limit, 'f', -1, 64))
	}

	if !slices.Equal(said, want) {
		t.Errorf("%s gives the limits %q, want %q", colorPage, said, want)
	}

	for _, rule := range pairs.Rules {
		isDim := strings.Contains(inOneLine(t, colorPage),
			"**Only `"+rule.Token+"` may have less on both its sides,**")
		if isDim != (rule.Use == contrast.Dim) {
			t.Errorf("%s says that %s is dim: %t", colorPage, rule.Token, isDim)
		}
	}
}

func TestThePageOfColorGivesWhatMissesTheLeastContrast(t *testing.T) {
	t.Parallel()

	page := strings.Join(strings.Fields(pages(t)[colorPage]), " ")

	said := regexp.MustCompile(`down to ([0-9.]+) where it crosses a filled button or a ` +
		`highlight; the line that a run of a chart stands on, ` +
		`([0-9.]+) in light and ([0-9.]+) in dark and in Brand; and the line of a ` +
		`progress bar, under the part that is done, ` +
		`([0-9.]+) in light and ([0-9.]+) in dark and in Brand`).FindStringSubmatch(page)
	if said == nil {
		t.Fatalf("%s does not say which lines miss the least contrast", colorPage)
	}

	runs := [4]string{1: said[2], 2: said[3], 3: said[3]}
	bars := [4]string{1: said[4], 2: said[5], 3: said[5]}

	const front, fill, run = "color.border.layer.front", "color.action.primary.$root",
		"color.data.series.$root"

	for _, permutation := range permutations(t) {
		seen := shownIn(permutation)
		column := columnOf(permutation.Input)
		got := [4]string{said[1], said[1], runs[column], bars[column]}
		want := [4]string{
			lc(t, seen, front, fill),
			lc(t, seen, front, "color.surface.highlight"),
			lc(t, seen, structure, run),
			lc(t, seen, fill, structure),
		}

		if got != want {
			t.Errorf("%s says %q in %v, want %q", colorPage, got, permutation.Input, want)
		}
	}
}

func TestThePageOfColorSaysWhichNamesEndInRoot(t *testing.T) {
	t.Parallel()

	roots := make(map[string]bool)

	for _, permutation := range permutations(t) {
		for _, token := range permutation.Tokens {
			if name, isRoot := strings.CutSuffix(token.Path, rootOf); isRoot {
				roots[name] = true
			}
		}
	}

	paired := make(map[string]bool)
	for _, name := range regexp.MustCompile(`"([a-z.]+)\.\$root"`).
		FindAllStringSubmatch(read(t, pairsFile), -1) {
		paired[name[1]] = true
	}

	page := strings.Join(strings.Fields(pages(t)[colorPage]), " ")
	said := regexp.MustCompile("There the names of ([^:]+) end in `\\$root`").FindString(page)
	got := namesIn(said)

	if want := slices.Sorted(maps.Keys(roots)); !slices.Equal(got, want) {
		t.Errorf("%s says that %q end in $root, the tokens %q", colorPage, got, want)
	}

	if want := slices.Sorted(maps.Keys(paired)); !slices.Equal(got, want) {
		t.Errorf("%s says that %q end in $root, the pairs %q", colorPage, got, want)
	}
}

func TestTheListOfTheRolesHoldsEachLookOfAScreen(t *testing.T) {
	t.Parallel()

	rows, shown := rowsOf(pages(t)[listName]), make(map[string]bool)

	for _, permutation := range permutations(t) {
		for name, look := range looksIn(permutation) {
			shown[name] = true

			row := rows[name]
			if !strings.Contains(row[0], look[0]) || row[columnOf(permutation.Input)] != look[1] {
				t.Errorf("the list has %q for %s, not %q", row, name, look)
			}
		}
	}

	if len(shown) != len(rows) {
		t.Errorf("the list has %d roles, the tokens %d", len(rows), len(shown))
	}
}

func block() *regexp.Regexp {
	return regexp.MustCompile("(?s)```.*?```")
}

func classesIn(rules string) []string {
	found := regexp.MustCompile(`\s(\.[a-z][a-z0-9-]*)`).FindAllStringSubmatch(rules, -1)
	classes := make([]string, 0, len(found))

	for _, class := range found {
		classes = append(classes, class[1])
	}

	return classes
}

func code() *regexp.Regexp {
	return regexp.MustCompile("`[^`]*`")
}

func columnOf(input dtcg.Input) int {
	if input["context"] == "brand" {
		return 3
	}

	return map[string]int{"light": 1, "dark": 2}[input["theme"]]
}

func document(t *testing.T) *dtcg.Document {
	t.Helper()

	loaded, err := dtcg.Load(decisions, "armorer.resolver.json")
	if err != nil {
		t.Fatal(err)
	}

	return loaded
}

func follow(t *testing.T, name, link string) {
	t.Helper()

	file, heading, hasHeading := strings.Cut(link, "#")
	target := path.Dir(name) + "/" + file

	if file == "" {
		target = name
	}

	if path.IsAbs(file) {
		t.Errorf("%s links to %s, which starts at the root", name, link)
	}

	_, err := os.Stat(target)
	if err != nil {
		t.Errorf("%s: %v", name, err)

		return
	}

	words := "# " + strings.ReplaceAll(heading, "-", " ") + "\n"
	if hasHeading && !strings.Contains(strings.ToLower(read(t, target)), words) {
		t.Errorf("%s links to %s, which has no such heading", name, link)
	}
}

func showsItsTarget(t *testing.T, name, words, address string) {
	t.Helper()

	shown, isPath := strings.CutPrefix(words, "`")
	target := path.Join(folder, path.Dir(name), address)

	if isPath && path.Clean(strings.TrimSuffix(shown, "`")) != target {
		t.Errorf("%s shows %s and links to %s", name, words, target)
	}
}

func lc(t *testing.T, seen map[string]oklch.RGB, shape, ground string) string {
	t.Helper()

	drawn, isDrawn := seen[shape]
	under, isUnder := seen[ground]

	if !isDrawn || !isUnder {
		t.Fatalf("no color of %s or of %s", shape, ground)
	}

	tenths := math.Round(math.Abs(contrast.Lc(drawn, under)) * 10)

	return strconv.FormatFloat(tenths/10, 'f', -1, 64)
}

func isClassOrValue(name string) bool {
	return regexp.MustCompile(`^[−.]`).MatchString(name)
}

func link() *regexp.Regexp {
	return regexp.MustCompile(`\[([^][]*)\]\(([^)]*)\)`)
}

func looksIn(permutation dtcg.Permutation) map[string][2]string {
	looks := make(map[string][2]string)

	if permutation.Input["medium"] == string(result.Sheet) {
		return looks
	}

	for _, token := range permutation.Tokens {
		color, isColor := dtcg.WithAlpha(token.Value)
		if !isColor || !strings.HasPrefix(token.Path, "color.") {
			continue
		}

		shown, _ := oklch.ToRGB(color.Color)

		look := "`" + shown.Hex() + "`"
		if color.Alpha != 1 {
			look += fmt.Sprintf(", alpha %v", color.Alpha)
		}

		looks[strings.TrimSuffix(token.Path, rootOf)] = [2]string{token.Description, look}
	}

	return looks
}

func namesIn(text string) []string {
	codes := code().FindAllString(text, -1)
	names := make([]string, 0, len(codes))

	for _, code := range codes {
		names = append(names, regexp.MustCompile(`[^\s/,"`+"`"+`]*\.[^\s/,"`+"`"+`]*`).
			FindAllString(code, -1)...)
	}

	return names
}

func pages(t *testing.T) map[string]string {
	t.Helper()

	names, err := filepath.Glob("*.md")
	if err != nil || len(names) == 0 {
		t.Fatalf("no page: %v", err)
	}

	found := make(map[string]string)
	for _, name := range append(names, listName) {
		found[name] = read(t, name)
	}

	return found
}

func pathsOf(t *testing.T) map[string]bool {
	t.Helper()

	paths := make(map[string]bool)

	for _, permutation := range permutations(t) {
		for _, token := range permutation.Tokens {
			names := strings.Split(token.Path, ".")
			for last := range names {
				paths[strings.Join(names[:last+1], ".")] = true
			}
		}
	}

	return paths
}

func permutations(t *testing.T) []dtcg.Permutation {
	t.Helper()

	all, err := document(t).Permutations()
	if err != nil {
		t.Fatal(err)
	}

	for index := range all {
		all[index].Tokens = slices.DeleteFunc(all[index].Tokens, func(token dtcg.Token) bool {
			return token.Deprecated != ""
		})
	}

	return all
}

func prose(page string) string {
	return link().ReplaceAllString(block().ReplaceAllString(page, ""), "")
}

func read(t *testing.T, name string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Clean(name))
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func rolesIn(t *testing.T, brand string) string {
	t.Helper()

	roles := make([]string, 0, 1)

	for _, permutation := range permutations(t) {
		for _, token := range permutation.Tokens {
			if token.Alias == brand && !slices.Contains(roles, token.Path) {
				roles = append(roles, token.Path)
			}
		}
	}

	return strings.Join(roles, " ")
}

func rowsOf(page string) map[string][4]string {
	rows := make(map[string][4]string)

	cells := strings.Repeat(` \| (.*)`, 4)

	for _, row := range regexp.MustCompile("(?m)^\\| `([^`]+)`"+cells+` \|$`).
		FindAllStringSubmatch(page, -1) {
		rows[row[1]] = [4]string(row[2:])
	}

	return rows
}

func shownIn(permutation dtcg.Permutation) map[string]oklch.RGB {
	seen := make(map[string]oklch.RGB)

	for _, token := range permutation.Tokens {
		if color, isColor := token.Value.(dtcg.Color); isColor {
			seen[token.Path], _ = oklch.ToRGB(color)
		}
	}

	return seen
}
