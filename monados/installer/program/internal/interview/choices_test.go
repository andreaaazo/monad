// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package interview

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	choicesMenu = `
other machines of alice
This one can have at once what another one has. Each can change later with no reinstall.
`
	homeLine = "audio fast, keyboard.layout ch, timeZone Europe/Zurich"
	awayLine = "audio saving, keyboard.layout us, timeZone UTC"

	goneField   = "role.workstation.gone.inside"
	layoutField = "role.workstation.keyboard.layout"
	powerField  = "role.workstation.hibernation"
)

func TestCompleteTakesAtOnceWhatAnotherMachineHasOrAsksEach(t *testing.T) {
	t.Parallel()

	for answer, asked := range map[string][]string{
		awayLine:      {"role", "user", "other", powerField},
		"ask me each": {"role", "user", "other", audioField, powerField, layoutField, "timeZone"},
	} {
		human := &person{answers: map[string]any{
			"role": "workstation", "user": "alice", "other": answer, powerField: true,
			audioField: "saving", layoutField: "us", "timeZone": "UTC",
		}}
		complete, askErr := choosing(t, human, false, home(), away()).
			Complete(t.Context(), theirs(), nil)
		want := chosen("workstation", map[string]any{
			"audio": "saving", "hibernation": true, "keyboard": map[string]any{"layout": "us"},
		}, "UTC")
		if askErr != nil || !reflect.DeepEqual(complete, want) ||
			!slices.Equal(human.asked, asked) {
			t.Errorf("%s: Complete() = %v, %v, want %v; asked %q, want %q",
				answer, complete, askErr, want, human.asked, asked)
		}
		if answer == awayLine && human.menu != choicesMenu {
			t.Errorf("Complete() asked %q, want %q", human.menu, choicesMenu)
		}
	}
}

func TestCompleteOffersEachSetThatFitsOnceTheMostAlikeFirst(t *testing.T) {
	t.Parallel()

	moving, twin := away(), home()
	moving.Battery, twin.Battery = true, true
	third := with(away(), audioField, "fast")
	thirdLine := "audio fast, keyboard.layout us, timeZone UTC"
	for name, trial := range map[string]struct {
		sets    []Choice
		want    []string
		battery bool
	}{
		"a desktop": {
			sets: []Choice{moving, home(), third}, want: []string{homeLine, thirdLine, awayLine},
		},
		"a laptop": {
			battery: true, sets: []Choice{home(), third, moving},
			want: []string{awayLine, homeLine, thirdLine},
		},
		"a laptop of who has a desktop": {
			battery: true, sets: []Choice{home()}, want: []string{homeLine},
		},
		"the same with a battery and without": {
			battery: true, sets: []Choice{home(), moving, twin}, want: []string{awayLine, homeLine},
		},
		"one that answers less": {
			sets: []Choice{{Answers: map[string]string{"timeZone": "UTC"}}, home()},
			want: []string{homeLine},
		},
		"a field gone": {sets: []Choice{with(home(), goneField, "on")}, want: []string{homeLine}},
		"a choice gone": {
			sets: []Choice{with(home(), audioField, "loud"), away()}, want: []string{awayLine},
		},
		"a layout gone": {
			sets: []Choice{with(home(), layoutField, "zz"), away()}, want: []string{awayLine},
		},
		"a zone gone":                 {sets: []Choice{with(home(), "timeZone", "Mars/Here")}},
		"a zone that is a folder":     {sets: []Choice{with(home(), "timeZone", "America/Knox")}},
		"neither a choice nor a text": {sets: []Choice{with(home(), powerField, "true")}},
	} {
		asked, offered := "other", trial.want
		if trial.want == nil {
			asked, offered = audioField, []string{"fast", "saving"}
		} else {
			offered = append(offered, "ask me each")
		}

		human := &person{}
		_, askErr := choosing(t, human, trial.battery, trial.sets...).
			Complete(t.Context(), theirs(), begun("workstation", nil))
		if !errors.Is(askErr, errAsked) || !slices.Equal(human.asked, []string{asked}) ||
			!slices.Equal(human.offered, offered) {
			t.Errorf("%s: Complete() = %v, asked %q %q, want %s %q",
				name, askErr, human.asked, human.offered, asked, offered)
		}
	}
}

func TestCompleteNeverReplacesWhatTheHostFileSays(t *testing.T) {
	t.Parallel()

	layout := func(name string) map[string]any { return map[string]any{"layout": name} }
	for name, trial := range map[string]struct {
		settings map[string]any
		added    map[string]any
		zone     string
		offered  []string
	}{
		"one setting": {
			settings: map[string]any{"audio": "saving"}, zone: "Europe/Zurich",
			added:   map[string]any{"keyboard": layout("ch")},
			offered: []string{"keyboard.layout ch, timeZone Europe/Zurich", "ask me each"},
		},
		"an empty group": {
			settings: map[string]any{"keyboard": make(map[string]any)}, zone: "Europe/Zurich",
			added: map[string]any{"audio": "fast", "keyboard": layout("ch")},
			offered: []string{
				homeLine, "audio saving, keyboard.layout ch, timeZone Europe/Zurich", "ask me each",
			},
		},
		"a setting that is a group": {
			settings: map[string]any{"audio": make(map[string]any)}, zone: "Europe/Zurich",
			added:   map[string]any{"keyboard": layout("ch")},
			offered: []string{"keyboard.layout ch, timeZone Europe/Zurich", "ask me each"},
		},
		"a group that is not one": {
			settings: map[string]any{"keyboard": "us"}, zone: "Europe/Zurich",
			added: map[string]any{"audio": "fast"},
			offered: []string{
				"audio fast, timeZone Europe/Zurich", "audio saving, timeZone Europe/Zurich",
				"ask me each",
			},
		},
		"all but one text": {
			settings: map[string]any{"audio": "saving"}, zone: "UTC",
			added: map[string]any{"keyboard": layout("ch")},
		},
		"all": {settings: map[string]any{"audio": "saving", "keyboard": layout("us")}, zone: "UTC"},
	} {
		trial.settings["hibernation"] = true
		current := begun("workstation", trial.settings)
		if trial.offered == nil {
			current["timeZone"] = trial.zone
		}
		human := &person{answers: map[string]any{"other": "", layoutField: ""}}
		complete, askErr := choosing(t, human, false, home(), with(home(), audioField, "saving")).
			Complete(t.Context(), theirs(), current)
		maps.Copy(trial.settings, trial.added)
		want := chosen("workstation", trial.settings, trial.zone)
		if askErr != nil || !reflect.DeepEqual(complete, want) ||
			!slices.Equal(human.offered, trial.offered) || len(human.asked) > 1 {
			t.Errorf("%s: Complete() = %v, %v, want %v, offered %q",
				name, complete, askErr, want, human.offered)
		}
	}
}

func TestCompleteOffersOneAnswerInItsOwnQuestion(t *testing.T) {
	t.Parallel()

	settings := map[string]any{
		"audio": "fast", "hibernation": true, "keyboard": map[string]any{"layout": "ch"},
	}
	menu := "\ntimeZone\nWhere it is.\n" +
		"Enter alone: Europe/Zurich, as on another machine of the same person.\n" +
		"Others of theirs have: UTC.\nAnswer: "
	for _, trial := range []struct {
		wrong             error
		inside            map[string]any
		role, typed, want string
	}{
		{role: "small", want: "Europe/Zurich"},
		{role: "small", typed: "UTC", want: "UTC"},
		{role: "small", typed: "Europe/Zurigo", wrong: errUnknown},
		{role: "workstation", inside: settings, want: "Europe/Zurich"},
	} {
		human := &person{answers: map[string]any{"timeZone": trial.typed}}
		complete, askErr := choosing(t, human, false, home(), away()).
			Complete(t.Context(), theirs(), begun(trial.role, trial.inside))
		want := chosen(trial.role, trial.inside, trial.want)
		if !errors.Is(askErr, trial.wrong) ||
			trial.wrong == nil && !reflect.DeepEqual(complete, want) {
			t.Errorf("Complete() = %v, %v, want %v, %v", complete, askErr, want, trial.wrong)
		}
		if human.text != menu || !slices.Equal(human.asked, []string{"timeZone"}) {
			t.Errorf("Complete() asked %q, %q, want %q alone", human.asked, human.text, menu)
		}
	}
}

func TestCompleteNamesNoOtherWhenEachMachineHasTheSame(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{"timeZone": ""}}
	_, askErr := choosing(t, human, false, home(), with(home(), audioField, "saving")).
		Complete(t.Context(), theirs(), begun("small", nil))
	if askErr != nil || !strings.HasSuffix(human.text, "of the same person.\nAnswer: ") {
		t.Errorf("Complete() = %v, and asked %q", askErr, human.text)
	}
}

func TestCompleteTakesNothingByEnterAloneWithNoOtherMachine(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{"timeZone": ""}}
	_, askErr := choosing(t, human, false).Complete(t.Context(), theirs(), begun("small", nil))
	if !errors.Is(askErr, errPattern) || human.text != "\ntimeZone\nWhere it is.\nAnswer: " {
		t.Errorf("Complete() = %v after %q, want %v", askErr, human.text, errPattern)
	}
}

func away() Choice {
	return Choice{Answers: map[string]string{
		audioField: "saving", layoutField: "us", "timeZone": "UTC",
	}}
}

func begun(role string, settings map[string]any) map[string]any {
	inside := make(map[string]any)
	maps.Copy(inside, settings)

	return map[string]any{"role": map[string]any{role: inside}, "user": "alice"}
}

func choosing(t *testing.T, human *person, battery bool, sets ...Choice) *Interview {
	t.Helper()

	folder := t.TempDir()
	for _, name := range []string{"ch", "us", "UTC", "Europe/Zurich", "America/Knox/Here"} {
		file := filepath.Join(folder, name)
		if folderErr := os.MkdirAll(filepath.Dir(file), 0o700); folderErr != nil {
			t.Fatal(folderErr)
		}
		if writeErr := os.WriteFile(file, nil, 0o600); writeErr != nil {
			t.Fatal(writeErr)
		}
	}
	others := known("alice")
	others.Chosen = Choices{"alice": sets, "bob": {with(home(), layoutField, "us")}}

	return New(
		human, &machine.Facts{Battery: battery}, "27.05",
		map[string]string{"layout": folder, "timeZone": folder}, others,
	)
}

func chosen(role string, settings map[string]any, zone string) map[string]any {
	complete := begun(role, settings)
	complete["timeZone"] = zone

	return complete
}

func home() Choice {
	return Choice{Answers: map[string]string{
		audioField: "fast", layoutField: "ch", "timeZone": "Europe/Zurich",
	}}
}

func theirs() *schema.Field {
	asked := user()
	asked.Fields["role"] = &schema.Field{Kind: schema.Variant, Fields: map[string]*schema.Field{
		"small": {Kind: schema.Group},
		"workstation": {Kind: schema.Group, Fields: map[string]*schema.Field{
			"audio":       {Kind: schema.Choice, Values: []string{"fast", "saving"}},
			"hibernation": {Kind: schema.Switch},
			"keyboard": {Kind: schema.Group, Fields: map[string]*schema.Field{
				"layout": {Kind: schema.Text},
			}},
		}},
	}}
	asked.Fields["timeZone"] = &schema.Field{
		Description: "Where it is.", Kind: schema.Text, Pattern: "UTC|[A-Z][a-z]+/[A-Z][a-z]+",
	}

	return asked
}

func with(set Choice, path, value string) Choice {
	set.Answers[path] = value

	return set
}
