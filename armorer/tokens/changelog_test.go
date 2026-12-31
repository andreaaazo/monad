// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestChangelogNamesEachMemberOfTheExtensions(t *testing.T) {
	t.Parallel()

	own := extensionsOfTokens().readSchema(t).Properties[extensionsName]
	want := slices.Sorted(maps.Keys(own.Properties))

	words := itemOf(t, changelog(t), "The member")
	got := regexp.MustCompile("`[a-z]+`").FindAllString(words, -1)
	slices.Sort(got)

	if strings.Join(got, " ") != "`"+strings.Join(want, "` `")+"`" {
		t.Errorf("CHANGELOG.md names the members %s, the schema %q", got, want)
	}
}

func TestChangelogCountsTheWindowsOfTheTwoRems(t *testing.T) {
	t.Parallel()

	wide := lengthsOf(t, view{"light", "evidence", "wide", "full"})["window.wide"].Value
	want := fmt.Sprintf("system, as 12 pixels, went to `wide` at %v pixels, and now does at %v. ",
		wide*12, wide*16)

	log := strings.Join(strings.Fields(changelog(t)), " ")
	if !strings.Contains(log, "In the views, a `rem` is 16 pixels, as CSS counts them, ") ||
		!strings.Contains(log, want) {
		t.Errorf("CHANGELOG.md does not say that a rem of 16 pixels changed this: %q", want)
	}
}

func TestChangelogNamesWhatIsThere(t *testing.T) {
	t.Parallel()

	release := strings.SplitN(changelog(t), "\n## [", 3)[1]

	held := readSheet(t) + readPage(t, "docs/slide.html") + readPage(t, "docs/cover.html")
	replaced := attributesIn(release, "`(--[^`]+)` is now `--")

	for _, name := range attributesIn(release, "`(--[^`]+)`") {
		if strings.Contains(held, " "+name+": ") == slices.Contains(replaced, name) {
			t.Errorf("CHANGELOG.md names %s, neither in the sheet or a page nor replaced", name)
		}
	}

	for _, name := range regexp.MustCompile("`(tokens/[^`]*)`").FindAllStringSubmatch(release, -1) {
		_, err := os.Stat("../" + name[1])
		if err != nil {
			t.Errorf("CHANGELOG.md names a file that is not there: %v", err)
		}
	}
}

func TestChangelogNamesTheRoles(t *testing.T) {
	t.Parallel()

	roles := allRoleNames(t)
	stands := namesThatStand(changelog(t))

	for _, role := range roles {
		if !stands[role] {
			t.Errorf("%s has no line in the changelog, or its last one removes it", role)
		}
	}

	for name, standing := range stands {
		if standing && !slices.Contains(roles, name) {
			t.Errorf("%s is in the changelog, neither a role nor removed", name)
		}
	}
}

func TestChangelogSpeaksOfNamesThatStand(t *testing.T) {
	t.Parallel()

	if lost := namesThatDoNotStand(changelog(t)); len(lost) > 0 {
		t.Errorf("the changelog speaks of %q, which do not stand", lost)
	}

	got := namesThatDoNotStand("# Changelog\n\nIt names `color.g`.\n" +
		"\n## [3]\n\n### Changed\n\n- `color.d`, `color.c`, `color.a`, `color.b`, `color.e`.\n" +
		"\n### Added\n\n- `color.c`.\n\n### Removed\n\n- `color.e`.\n" +
		"\n### Fixed\n\n- `color.f`.\n- The choice `h`: `i`, `j`.\n" +
		"\n## [2]\n\n### Removed\n\n- `color.b`.\n" +
		"\n## [1]\n\n### Added\n\n- `color.a`, `color.b`.\n- The choice `h`: `j`.\n")
	want := []string{"color.d", "color.b", "color.f", "choice.h.i", "color.g"}

	if !slices.Equal(got, want) {
		t.Errorf("names that do not stand: got %q, want %q", got, want)
	}
}

func TestChangelogNamesSelectorsOfTheWebPage(t *testing.T) {
	t.Parallel()

	rules := webPageRules(t)
	named := regexp.MustCompile("`([^` ]+::[a-z]+)`").FindAllStringSubmatch(changelog(t), -1)

	if len(named) == 0 {
		t.Fatal("CHANGELOG.md names no selector of docs/web.md")
	}

	for _, name := range named {
		if !strings.Contains(rules, "\n"+name[1]+" {") {
			t.Errorf("CHANGELOG.md names %s, which no rule of docs/web.md has", name[1])
		}
	}
}

func TestChangelogSaysWhereANarrowWindowStarts(t *testing.T) {
	t.Parallel()

	want := []string{
		"Added: The choice `medium`: `wide`, a window of 75 rem or more; `narrow`, a window " +
			"under 75 rem;",
		"Changed: `wide`, of the choice `medium`, is a window of 75 rem or more: it was every " +
			"window. Under that, take `narrow` in the views.",
	}
	got := make([]string, 0, len(want))

	for section := range strings.SplitSeq(changelog(t), "\n#") {
		heading, entries, _ := strings.Cut(section, "\n")

		for entry := range strings.SplitSeq(entries, "\n- ") {
			entry = strings.Join(strings.Fields(entry), " ")
			if strings.Contains(entry, "`narrow`") && strings.Contains(entry, " rem") {
				got = append(got, strings.Trim(heading, "# ")+": "+entry)
			}
		}
	}

	if !slices.EqualFunc(got, want, strings.HasPrefix) {
		t.Errorf("the changelog says %q, want %q", got, want)
	}
}

func TestChangelogNamesTheChoices(t *testing.T) {
	t.Parallel()

	want := make([]string, 0)

	for _, modifier := range load(t).Modifiers() {
		for _, name := range modifier.Contexts {
			want = append(want, "choice."+modifier.Name+"."+name)
		}
	}

	slices.Sort(want)

	if got := choicesThatStand(changelog(t)); !slices.Equal(got, want) {
		t.Errorf("the changelog gives the choices %q, want %q", got, want)
	}
}

func TestChangelogNamesTheDefaultOfEachChoice(t *testing.T) {
	t.Parallel()

	text := strings.Join(strings.Fields(changelog(t)), " ")

	for _, modifier := range load(t).Modifiers() {
		said := regexp.MustCompile(
			"- The choice `" + modifier.Name + "`: [^.]*\\. With none made, ([a-z]+)\\.",
		).FindStringSubmatch(text)
		if len(said) != 2 || said[1] != modifier.Default {
			t.Errorf(
				"the changelog gives %s the default %q, want %s",
				modifier.Name,
				said,
				modifier.Default,
			)
		}
	}
}

func TestNewestReleaseSaysWhichChoicesStand(t *testing.T) {
	t.Parallel()

	got := choicesThatStand("# Changelog\n" +
		"\n## [2]\n\n### Removed\n\n- The choice `a`: `b`.\n" +
		"\n### Added\n\n- The choice `d-1`: `G`, as `color.e`,\n`f`;\n\n  or `h 2`.\n- Not `i`.\n" +
		"\n## [1]\n\n### Added\n\n- The choice `a`: `b`, `c`.\n#### Not `j`\n")
	want := []string{"choice.a.c", "choice.d-1.G", "choice.d-1.f", "choice.d-1.h 2"}

	if !slices.Equal(got, want) {
		t.Errorf("choices that stand: got %q, want %q", got, want)
	}
}

func TestNewestReleaseSaysWhichNamesStand(t *testing.T) {
	t.Parallel()

	got := namesThatStand("# Changelog\n" +
		"\n## [2]\n\n### Deprecated\n\n- `color.h`.\n\n### Removed\n\n- `color.a`.\n" +
		"\n### Added\n\n- `color.b`, for `color.a`.\n- `color.h`.\n" +
		"\n## [1]\n\n### Added\n\n- `color.a`, `color.c`, `color.f`.\n" +
		"\n### Changed\n\n- `color.a`, `color.e`.\n" +
		"\n### Deprecated\n\n- `color.f`: take `color.c`,\n  `color.c` or `color.g`.\n" +
		"\n### Removed\n\n- `color.b`, `color.d`.\n")

	want := map[string]bool{
		"color.a": false, "color.b": true, "color.c": true, "color.d": false, "color.f": false,
		"color.h": false,
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestChangelogNamesEachMemberOfAStyle(t *testing.T) {
	t.Parallel()

	want := append(slices.Collect(maps.Keys(membersInSchema(t, "style"))), "tokens")
	slices.Sort(want)

	item := itemOf(t, changelog(t), "The styles of the text in the same")
	if got := namesInQuotes(item); !slices.Equal(got, want) {
		t.Errorf("CHANGELOG.md names %q for a style in the views, want %q", got, want)
	}
}

func namesThatDoNotStand(changelog string) []string {
	lost := make([]string, 0)
	older := make(map[string]bool)

	releases := strings.Split(choicesByName(changelog), "\n## ")
	for _, release := range slices.Backward(releases) {
		here := namesInRelease(release)

		for _, name := range changelogName().FindAllStringSubmatch(release, -1) {
			if _, named := here[name[1]]; !named && !older[name[1]] {
				lost = append(lost, name[1])
			}
		}

		maps.Copy(older, here)
	}

	return lost
}

func changelogName() *regexp.Regexp {
	return regexp.MustCompile(
		"`((?:choice|color|data|edge|layout|mark|motion|page|space|target|type|window)\\.[^`]+)`",
	)
}

func choicesByName(changelog string) string {
	entry := regexp.MustCompile("^- The choice `([^`]+)`")
	word := regexp.MustCompile("`([^`.]+)`")
	lines := make([]string, 0)
	choice := ""

	for line := range strings.Lines(changelog) {
		head := entry.FindStringSubmatch(line)

		switch {
		case head != nil:
			choice = head[1]
			line = strings.TrimPrefix(line, head[0])
		case strings.ContainsAny(line[:1], "-#"):
			choice = ""
		default:
		}

		if choice != "" {
			line = word.ReplaceAllString(line, "`choice."+choice+".$1`")
		}

		lines = append(lines, line)
	}

	return strings.Join(lines, "")
}

func choicesThatStand(changelog string) []string {
	choices := make([]string, 0)

	for name, standing := range namesThatStand(choicesByName(changelog)) {
		if standing && strings.HasPrefix(name, "choice.") {
			choices = append(choices, name)
		}
	}

	slices.Sort(choices)

	return choices
}

func namesInRelease(release string) map[string]bool {
	names, old := changelogName(), regexp.MustCompile("^- `[^`]+`")
	stands := make(map[string]bool)
	kind := ""

	for line := range strings.Lines(release) {
		if strings.HasPrefix(line, "### ") {
			kind = strings.TrimSpace(line)
		}

		switch kind {
		case "### Added", "### Removed":
		case "### Deprecated":
			line = old.FindString(line)
		default:
			continue
		}

		for _, name := range names.FindAllStringSubmatch(line, -1) {
			standing, known := stands[name[1]]
			stands[name[1]] = kind == "### Added" && (standing || !known)
		}
	}

	return stands
}

func namesThatStand(changelog string) map[string]bool {
	stands := make(map[string]bool)

	for release := range strings.SplitSeq(changelog, "\n## ") {
		older := namesInRelease(release)
		maps.Copy(older, stands)
		stands = older
	}

	return stands
}
