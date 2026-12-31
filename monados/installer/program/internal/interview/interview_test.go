// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package interview

import (
	"context"
	"encoding/json"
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
	kindStart = `
role.workstation.disks.bulk.type
Is this disk a hard disk or an SSD? Linux cannot be sure: a USB adapter or a disk card can
answer in the place of the disk.
  Slow, 0 MB, SSD or hard disk, `
	kindEnd = `
A hard disk spins: its label gives a speed, as 5400 or 7200 RPM, and you can hear it. An SSD
has nothing that moves.
`

	bulkLink  = "/dev/disk/by-id/scsi-2"
	mainLink  = "/dev/disk/by-id/nvme-Fast_SERIAL_1"
	otherLink = "/dev/disk/by-id/nvme-Fast_SERIAL"

	audioField = "role.workstation.audio"
)

var (
	errAsked = errors.New("nothing should be asked")
	errHosts = errors.New("nobody else has hosts")
)

type person struct {
	mute    error
	answers map[string]any
	menu    string
	agreed  []string
	asked   []string
	offered []string
	said    []string
	least   int
}

func (human *person) Choose(_ context.Context, question string, options []string) (int, error) {
	human.menu, human.offered = question, options
	answer, askErr := human.answer(question)
	if askErr != nil {
		return 0, askErr
	}
	for position, option := range options {
		if text, isText := answer.(string); isText && strings.HasPrefix(option, text) {
			return position, nil
		}
	}

	return 0, errAsked
}

func (human *person) ChooseSome(
	_ context.Context, question string, options []string, least int,
) ([]int, error) {
	human.menu, human.offered, human.least = question, options, least
	answer, askErr := human.answer(question)
	positions, isList := answer.([]int)
	if !isList {
		return nil, errors.Join(askErr, errAsked)
	}

	return positions, nil
}

func (human *person) Confirm(_ context.Context, question string) (bool, error) {
	human.agreed = append(human.agreed, question)
	answer, askErr := human.answer(question)
	if askErr != nil {
		return false, askErr
	}

	confirmed, isSwitch := answer.(bool)
	if !isSwitch {
		return false, errAsked
	}

	return confirmed, nil
}

func (human *person) Say(message string) error {
	human.said = append(human.said, message)

	return human.mute
}

func (human *person) Text(
	_ context.Context, question string, check func(answer string) error,
) (string, error) {
	answer, askErr := human.answer(question)
	if askErr != nil {
		return "", askErr
	}
	text, isText := answer.(string)
	if !isText {
		return "", errAsked
	}

	return text, check(text)
}

func (human *person) answer(question string) (any, error) {
	path := strings.FieldsFunc(question, func(letter rune) bool {
		return letter == '\n' || letter == ' '
	})[0]
	human.asked = append(human.asked, path)

	answer, known := human.answers[path]
	if !known {
		return nil, errAsked
	}
	if queue, isQueue := answer.([]string); isQueue && len(queue) > 0 {
		human.answers[path] = queue[1:]

		return queue[0], nil
	}
	if queue, isQueue := answer.([]any); isQueue {
		human.answers[path] = queue[1:]

		return queue[0], nil
	}

	return answer, nil
}

func TestCompleteAsksForEverythingOfANewHost(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{
		"role":                               "workstation",
		"role.workstation.disks.main.device": "Fast",
		"role.workstation.disks.main.holds":  make([]int, 0),
		"role.workstation.disks.bulk":        true,
		"role.workstation.disks.bulk.device": "Slow",
		"role.workstation.disks.bulk.holds":  []int{0, 1},
		"role.workstation.hibernation":       true,
		"timeZone":                           "Europe/Zurich",
	}}

	complete, askErr := interviewer(t, human).Complete(t.Context(), host(), nil)
	if askErr != nil {
		t.Fatal(askErr)
	}
	if want := answers(); !reflect.DeepEqual(complete, want) {
		t.Fatalf("Complete() = %v, want %v", complete, want)
	}
}

func TestCompleteAsksForTheRoleThenForThePersonThenForTheSettings(t *testing.T) {
	t.Parallel()

	for role, trial := range map[string]struct {
		facts    *machine.Facts
		settings map[string]any
		people   []string
		asked    []string
	}{
		cloudRole: {
			facts: places(), settings: map[string]any{cloudDisk: "First"},
			people: []string{"alice"},
			asked:  []string{"role", "user", "repository", cloudDisk, "timeZone"},
		},
		serverRole: {
			facts:    ready(serverDisksHere()),
			settings: map[string]any{serverDisks: []int{0}, "Disk": true},
			people:   []string{"alice"},
			asked:    []string{"role", "user", "repository", serverDisks, "Disk", "timeZone"},
		},
		"workstation": {
			facts: &machine.Facts{}, settings: map[string]any{audioField: true},
			people: []string{someoneNew, "alice"},
			asked:  []string{"role", "user", "user", "repository", audioField, "timeZone"},
		},
	} {
		t.Run(role, func(t *testing.T) {
			t.Parallel()

			human := &person{answers: map[string]any{
				"repository": "alice/monad", "role": role, "timeZone": "UTC", "user": trial.people,
			}}
			maps.Copy(human.answers, trial.settings)
			others := aliceWith(nil)
			others.Real = func(context.Context) ([]Person, error) {
				return []Person{{Name: "alice", Keys: map[string]string{"laptop": aliceKey}}}, nil
			}

			complete, askErr := New(human, trial.facts, "27.05", nil, others).
				Complete(t.Context(), tied(), nil)
			if askErr != nil || !slices.Equal(human.asked, trial.asked) {
				t.Errorf("Complete() = %v after %q, want %q", askErr, human.asked, trial.asked)
			}
			if complete["user"] != "alice" || complete["repository"] != "alice/monad" {
				t.Errorf("Complete() = %v, want alice and alice/monad at its top", complete)
			}
		})
	}
}

func TestCompleteLeavesTheAnswersItWasGivenAsTheyWere(t *testing.T) {
	t.Parallel()

	current := map[string]any{"timeZone": "UTC"}
	human := &person{answers: map[string]any{
		"repository": "alice/monad", "role": "workstation", audioField: true, "user": "alice",
	}}
	_, askErr := New(human, &machine.Facts{}, "27.05", nil, aliceWith(nil)).
		Complete(t.Context(), tied(), current)
	if askErr != nil || !reflect.DeepEqual(current, map[string]any{"timeZone": "UTC"}) {
		t.Errorf("Complete() = %v, and changed what it was given: %v", askErr, current)
	}

	settings := make(map[string]any)
	current = map[string]any{
		"repository": "alice/monad", "role": map[string]any{"workstation": settings},
		"timeZone": "UTC", "user": "alice",
	}
	_, askErr = New(human, &machine.Facts{}, "27.05", nil, aliceWith(nil)).
		Complete(t.Context(), tied(), current)
	if askErr != nil || len(settings) != 0 {
		t.Errorf("Complete() = %v, and changed the settings it was given: %v", askErr, settings)
	}
}

func TestCompleteAsksEveryKindThatTheISOWrites(t *testing.T) {
	t.Parallel()

	written, readErr := os.ReadFile("../schema/testdata/questions.json")
	if readErr != nil {
		t.Fatal(readErr)
	}
	asked := &schema.Field{}
	if decodeErr := json.Unmarshal(written, asked); decodeErr != nil {
		t.Fatal(decodeErr)
	}

	answered, askErr := interviewer(t, &person{answers: map[string]any{
		"choice":       "two",
		"group.inside": "in",
		"list":         []int{0},
		"optional":     "maybe",
		"required":     []int{1},
		"switch":       true,
		"text":         "abc",
		"variant":      "one",
	}}).Complete(t.Context(), asked, map[string]any{"worked": 512})
	want := map[string]any{
		"choice":   "two",
		"group":    map[string]any{"inside": "in"},
		"list":     []any{"one"},
		"optional": "maybe",
		"required": []any{"two"},
		"switch":   true,
		"table":    make(map[string]any),
		"text":     "abc",
		"variant":  map[string]any{"one": make(map[string]any)},
		"worked":   512,
	}
	if askErr != nil || !reflect.DeepEqual(answered, want) {
		t.Errorf("Complete = %v, %v, want %v", answered, askErr, want)
	}
}

func TestCompleteAsksNothingOfAHostThatIsRight(t *testing.T) {
	t.Parallel()

	human := &person{}
	complete, askErr := interviewer(t, human).Complete(t.Context(), host(), answers())
	if askErr != nil || !reflect.DeepEqual(complete, answers()) {
		t.Fatalf("Complete() = %v, %v", complete, askErr)
	}
}

func TestCompleteKeepsTheKeyboardsOfAHost(t *testing.T) {
	t.Parallel()

	current, want := answers(), answers()
	for _, listed := range []map[string]any{current, want} {
		workstation(t, listed)["keyboards"] = map[string]any{"device": "de", "keychron": "ch"}
	}

	complete, askErr := interviewer(t, &person{}).Complete(t.Context(), host(), current)
	if askErr != nil || !reflect.DeepEqual(complete, want) {
		t.Fatalf("Complete() = %v, %v, want %v", complete, askErr, want)
	}
}

func TestCompleteAsksOnlyWhatIsMissing(t *testing.T) {
	t.Parallel()

	current := answers()
	delete(workstation(t, current), "hibernation")
	human := &person{answers: map[string]any{"role.workstation.hibernation": true}}

	complete, askErr := interviewer(t, human).Complete(t.Context(), host(), current)
	if askErr != nil || !reflect.DeepEqual(complete, answers()) || len(human.asked) != 1 {
		t.Fatalf("Complete() = %v, %v, after asking %q", complete, askErr, human.asked)
	}
}

func TestCompleteCorrectsWhatDoesNotMatchTheMachine(t *testing.T) {
	t.Parallel()

	current := answers()
	workstation(t, current)["battery"] = true
	main := disk(t, current, "main")
	main["device"], main["type"] = "/dev/disk/by-id/nvme-gone", "ssd"
	disk(t, current, "bulk")["type"] = "ssd"
	human := &person{answers: map[string]any{
		"role.workstation.battery":           true,
		"role.workstation.disks.main.device": "Fast",
		"role.workstation.disks.bulk.type":   true,
	}}

	complete, askErr := interviewer(t, human).Complete(t.Context(), host(), current)
	if askErr != nil || !reflect.DeepEqual(complete, answers()) {
		t.Fatalf("Complete() = %v, %v", complete, askErr)
	}
	want := []string{
		"\nNo disk of this machine has the name /dev/disk/by-id/nvme-gone for itself alone." +
			"\nIf it is only unplugged, press Ctrl+C, turn this machine off and plug it in.",
	}
	if !slices.Equal(human.said, want) {
		t.Fatalf("Complete() said %q, want %q", human.said, want)
	}
}

func TestCompleteAsksWhetherADiskSpinsWhenItCannotBeSure(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		answer string
		device string
		claim  string
		told   string
		want   string
	}{
		"one that says so": {
			answer: "hard disk", device: "/dev/disk/by-id/gone", claim: "hdd", want: "hdd",
			told: "; it says: hard disk",
		},
		"one whose owner knows better": {
			answer: "SSD", device: "/dev/disk/by-id/gone", claim: "hdd", want: "ssd",
			told: "; it says: hard disk",
		},
		"one that says nothing": {
			answer: "SSD", device: "/dev/disk/by-id/gone", want: "ssd",
			told: "; it does not say",
		},
		"one whose owner said it already": {device: bulkLink, claim: "hdd", want: "nvme"},
	} {
		human := &person{answers: map[string]any{
			"role.workstation.disks.bulk.device": "Slow",
			"role.workstation.disks.bulk.type":   trial.answer,
		}}
		asking := interviewer(t, human)
		asking.facts.Disks[1].Type, asking.facts.Disks[1].Claim = "", trial.claim
		current := answers()
		bulk := disk(t, current, "bulk")
		bulk["device"], bulk["type"] = trial.device, "nvme"

		complete, askErr := asking.Complete(t.Context(), host(), current)
		if askErr != nil {
			t.Fatal(askErr)
		}
		if found := disk(t, complete, "bulk")["type"]; found != trial.want {
			t.Errorf("%s: Complete() wrote %v, want %s", name, found, trial.want)
		}
		if trial.told != "" && (!strings.HasPrefix(human.menu, kindStart) ||
			!strings.HasSuffix(human.menu, trial.told+kindEnd)) {
			t.Errorf("%s: Complete() asked %q", name, human.menu)
		}
	}
}

func TestCompleteKeepsWhatThePersonDoesNotWantToCorrect(t *testing.T) {
	t.Parallel()

	current := answers()
	workstation(t, current)["battery"] = true
	human := &person{answers: map[string]any{"role.workstation.battery": false}}

	complete, askErr := interviewer(t, human).Complete(t.Context(), host(), current)
	if askErr != nil || !reflect.DeepEqual(workstation(t, complete)["battery"], true) {
		t.Fatalf("Complete() = %v, %v", complete, askErr)
	}
}

func TestCompleteNeverUsesADiskTwice(t *testing.T) {
	t.Parallel()

	current := answers()
	bulk := disk(t, current, "bulk")
	bulk["device"], bulk["type"] = mainLink, "nvme"
	disk(t, current, "main")["device"] = otherLink
	human := &person{answers: map[string]any{
		"role.workstation.disks.bulk.device": "Fast",
	}}

	_, askErr := interviewer(t, human).Complete(t.Context(), host(), current)
	want := "\nThe disk " + mainLink + " is already used."
	if !errors.Is(askErr, errAsked) || !slices.Equal(human.said, []string{want}) {
		t.Fatalf("Complete() = %v, said %q, want %q", askErr, human.said, want)
	}
}

func TestCompleteStopsWithoutADisk(t *testing.T) {
	t.Parallel()

	told := "role: disks: main: device: there is no other disk to install on"
	for want, unnamed := range map[string][]machine.Disk{
		told: nil,
		told + `
Left out, as no name in /dev/disk/by-id is theirs alone:
  Twin, 1 GB, SSD, /dev/sda
  Plain, 1 GB, hard disk, /dev/vda`: {
			{Links: []string{"/dev/sda"}, Model: "Twin", Size: 1 << 30, Type: "ssd"},
			{Links: []string{"/dev/vda"}, Model: "Plain", Size: 1 << 30, Type: "hdd"},
		},
	} {
		facts := &machine.Facts{Unnamed: unnamed}
		human := &person{answers: map[string]any{"role": "workstation"}}

		_, askErr := New(human, facts, "27.05", nil, Others{}).Complete(t.Context(), host(), nil)
		if !errors.Is(askErr, errNoDisk) || askErr.Error() != want {
			t.Errorf("Complete() = %q, want %q", askErr, want)
		}
	}
}

func TestCompleteNeverTakesTheTwinOfADiskThatIsUnplugged(t *testing.T) {
	t.Parallel()

	human := &person{}
	asking := interviewer(t, human)
	asking.facts.Disks[0].Links = []string{"/dev/disk/by-id/nvme-Fast_TWIN_1"}
	asking.facts.Disks[0].Monados = true

	_, askErr := asking.Complete(t.Context(), host(), answers())
	offered := []string{"Fast, 0 MB, NVMe SSD, nvme-Fast_TWIN_1, holds partitions of a monadOS"}
	if !errors.Is(askErr, errAsked) || len(human.said) != 1 ||
		!strings.Contains(human.said[0], mainLink) || !slices.Equal(human.offered[:1], offered) {
		t.Errorf("Complete() = %v, said %q, offered %q", askErr, human.said, human.offered)
	}
}

func TestCompleteSaysWhatTheNameOfADiskTells(t *testing.T) {
	t.Parallel()

	current := answers()
	delete(disk(t, current, "main"), "device")
	delete(disk(t, current, "bulk"), "device")
	human := &person{answers: map[string]any{"role.workstation.disks.bulk.device": "Slow"}}
	asking := interviewer(t, human)
	asking.facts.Unnamed = []machine.Disk{
		{Links: []string{"/dev/sda"}, Model: "Twin", Type: "ssd"},
	}

	_, askErr := asking.Complete(t.Context(), host(), current)
	if !errors.Is(askErr, errAsked) {
		t.Fatalf("Complete() = %v, want it to stop at the main disk", askErr)
	}
	menu := `
role.workstation.disks.main.device

The host file gets the name of the disk, which holds its serial number,` +
		` and the repository is public.
Left out, as no name in /dev/disk/by-id is theirs alone:
  Twin, 0 MB, SSD, /dev/sda
`
	offered := []string{
		"Fast, 0 MB, NVMe SSD, nvme-Fast_SERIAL_1",
		"Slow, 0 MB, hard disk, scsi-2 (without the serial number of the disk itself:" +
			" another one in its place can have this name)",
	}
	if human.menu != menu || !slices.Equal(human.offered, offered) {
		t.Errorf("Complete() asked %q %q, want %q %q", human.menu, human.offered, menu, offered)
	}
}

func TestCompleteRefusesATextThatCannotBe(t *testing.T) {
	t.Parallel()

	for zone, want := range map[string]error{
		"zurich":        errPattern,
		"Europe/Zurigo": errUnknown,
		"../etc/passwd": errPattern,
	} {
		current := answers()
		delete(current, "timeZone")
		human := &person{answers: map[string]any{"timeZone": zone}}

		_, askErr := interviewer(t, human).Complete(t.Context(), host(), current)
		if !errors.Is(askErr, want) {
			t.Errorf("Complete() with %q = %v, want %v", zone, askErr, want)
		}
	}
}

func TestCompleteAsksForThePersonOfTheHost(t *testing.T) {
	t.Parallel()

	offered := []string{"someone new", "alice", "bob"}
	for name, trial := range map[string]struct {
		current map[string]any
		user    string
		answers []string
		people  []string
		offered []string
	}{
		"the host names them": {
			current: map[string]any{"user": "carol"}, people: offered[1:], user: "carol",
		},
		"nobody is there": {answers: []string{"alice"}, user: "alice"},
		"they are there": {
			answers: []string{"alice"}, people: offered[1:], offered: offered, user: "alice",
		},
		"they are new": {
			answers: []string{"someone new", "carol"}, people: offered[1:], offered: offered,
			user: "carol",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			human := &person{answers: map[string]any{"user": trial.answers}}
			asking := New(human, &machine.Facts{}, "27.05", nil, known(trial.people...))
			complete, askErr := asking.Complete(t.Context(), user(), trial.current)
			if askErr != nil || complete["user"] != trial.user {
				t.Errorf("Complete() = %v, %v, want %q", complete, askErr, trial.user)
			}
			if !slices.Equal(human.offered, trial.offered) {
				t.Errorf("Complete() offered %q, want %q", human.offered, trial.offered)
			}
		})
	}
}

func TestCompleteRefusesANewPersonWhoCannotBe(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]error{
		"alice": errTaken, "bob": errTaken, "Carol": errPattern,
	} {
		human := &person{answers: map[string]any{"user": []string{"someone new", name}}}
		asking := New(
			human,
			&machine.Facts{},
			"27.05",
			nil,
			known("alice", "bob"),
		)

		_, askErr := asking.Complete(t.Context(), user(), nil)
		if !errors.Is(askErr, want) {
			t.Errorf("Complete() with %q = %v, want %v", name, askErr, want)
		}
	}
}

func TestCompleteOffersTheRepositoriesOfTheOtherHosts(t *testing.T) {
	t.Parallel()

	hosts := []Host{
		{Name: "desktop", Repository: "alice/newer"},
		{Name: "laptop", Repository: "alice/monad"},
		{Name: "studio", Repository: "alice/newer"},
	}
	offered := []string{
		"another one", "alice/newer, used by desktop, studio", "alice/monad, used by laptop",
	}
	for name, trial := range map[string]struct {
		want    string
		answers []string
		hosts   []Host
		offered []string
	}{
		"the person has no other host": {answers: []string{"alice/new"}, want: "alice/new"},
		"it is the first one": {
			answers: offered[1:2], hosts: hosts, offered: offered, want: "alice/newer",
		},
		"it is the second one": {
			answers: offered[2:], hosts: hosts, offered: offered, want: "alice/monad",
		},
		"it is another one": {
			answers: []string{"another one", "alice/new"}, hosts: hosts, offered: offered,
			want: "alice/new",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			human := &person{answers: map[string]any{
				audioField: true, "repository": trial.answers, "timeZone": "UTC", "user": "alice",
			}}
			asking := New(human, &machine.Facts{}, "27.05", nil, aliceWith(trial.hosts))
			complete, askErr := asking.Complete(t.Context(), tied(), named("workstation"))
			if askErr != nil || complete["repository"] != trial.want {
				t.Errorf("Complete() = %v, %v, want %q", complete, askErr, trial.want)
			}
			if !slices.Equal(human.offered, trial.offered) {
				t.Errorf("Complete() offered %q, want %q", human.offered, trial.offered)
			}
		})
	}
}

func TestCompleteAsksForTheUserThenForTheRepository(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{
		audioField: true, "repository": "alice/monad", "timeZone": "UTC", "user": "alice",
	}}
	others := aliceWith([]Host{{Name: "desktop", Repository: "alice/monad"}})

	_, askErr := New(human, &machine.Facts{}, "27.05", nil, others).
		Complete(t.Context(), tied(), named("workstation"))
	want := []string{"user", "repository", audioField, "timeZone"}
	if askErr != nil || !slices.Equal(human.asked, want) {
		t.Errorf("Complete() = %v after asking %q, want %q", askErr, human.asked, want)
	}
	if want := "\nrepository\nWhere it updates from.\n"; human.menu != want {
		t.Errorf("Complete() offered the repositories under %q, want %q", human.menu, want)
	}
}

func TestCompleteKeepsTheRepositoryOfAHost(t *testing.T) {
	t.Parallel()

	current := map[string]any{
		"repository": "carol/monad",
		"role":       map[string]any{"workstation": map[string]any{"audio": true}},
		"timeZone":   "UTC", "user": "alice",
	}
	human := &person{}
	others := aliceWith([]Host{{Name: "desktop", Repository: "alice/monad"}})

	complete, askErr := New(human, &machine.Facts{}, "27.05", nil, others).
		Complete(t.Context(), tied(), current)
	if askErr != nil || !reflect.DeepEqual(complete, current) || len(human.asked) != 0 {
		t.Errorf("Complete() = %v, %v, want %v", complete, askErr, current)
	}
}

func TestCompleteRefusesARepositoryThatCannotBe(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{
		"repository": []string{"another one", "monad"}, "user": "alice",
	}}
	others := aliceWith([]Host{{Name: "desktop", Repository: "alice/monad"}})

	_, askErr := New(human, &machine.Facts{}, "27.05", nil, others).
		Complete(t.Context(), tied(), named("workstation"))
	if !errors.Is(askErr, errPattern) {
		t.Errorf("Complete() = %v, want %v", askErr, errPattern)
	}
}

func TestCompleteRefusesARoleThatIsNotOneWithItsSettings(t *testing.T) {
	t.Parallel()

	settings := make(map[string]any)
	for name, role := range map[string]any{
		"a name alone":          serverRole,
		"an unknown one":        map[string]any{"laptop": settings},
		"no settings":           map[string]any{serverRole: nil},
		"none":                  settings,
		"nothing":               nil,
		"settings in a list":    map[string]any{serverRole: make([]any, 0)},
		"two":                   map[string]any{serverRole: settings, "workstation": settings},
		"two, one is unknown":   map[string]any{"laptop": settings, serverRole: settings},
		"two, one has no value": map[string]any{cloudRole: nil, "workstation": settings},
	} {
		human := &person{answers: map[string]any{userField: "alice"}}
		_, askErr := New(human, ready(serverDisksHere()), "27.05", nil, aliceWith(nil)).
			Complete(t.Context(), tied(), map[string]any{"role": role})
		told := "role: name one alone, with its settings in braces: cloud, server, workstation"
		if !errors.Is(askErr, errRole) || askErr.Error() != told || human.asked != nil {
			t.Errorf("%s: Complete() = %v after %q, want %q", name, askErr, human.asked, told)
		}
	}
}

func TestCompleteStopsWhenNothingIsChosen(t *testing.T) {
	t.Parallel()

	variant := &schema.Field{Kind: schema.Variant, Fields: map[string]*schema.Field{"one": {}}}
	for name, asked := range map[string]*schema.Field{
		"role": tied(), "user": user(),
		"variant": {Kind: schema.Group, Fields: map[string]*schema.Field{"variant": variant}},
	} {
		human := &person{}
		asking := New(human, &machine.Facts{}, "27.05", nil, known("alice"))

		_, askErr := asking.Complete(t.Context(), asked, nil)
		if !errors.Is(askErr, errAsked) || !slices.Equal(human.asked, []string{name}) {
			t.Errorf("Complete() = %v after asking %q, want %s alone", askErr, human.asked, name)
		}
	}
}

func TestCompleteRefusesARepositoryOfAnotherHostThatCannotBe(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{"repository": "another one", "user": "alice"}}
	others := aliceWith([]Host{
		{Name: "desktop", Repository: "alice/monad"},
		{Name: "laptop", Repository: "alice/monad\r"},
	})

	_, askErr := New(human, &machine.Facts{}, "27.05", nil, others).
		Complete(t.Context(), tied(), named("workstation"))
	if !errors.Is(askErr, errPattern) || !strings.Contains(askErr.Error(), "laptop") {
		t.Errorf("Complete() = %v, want it to refuse the one of laptop", askErr)
	}
	if want := []string{"user"}; !slices.Equal(human.asked, want) {
		t.Errorf("Complete() asked %q, want %q", human.asked, want)
	}
}

func TestCompleteStopsWhenItCannotReadTheOtherHosts(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{"repository": "alice/monad", "user": "bob"}}

	_, askErr := New(human, &machine.Facts{}, "27.05", nil, aliceWith(nil)).
		Complete(t.Context(), tied(), named("workstation"))
	if want := []string{"user"}; !errors.Is(askErr, errHosts) || !slices.Equal(human.asked, want) {
		t.Errorf("Complete() = %v after asking %q, want %v", askErr, human.asked, errHosts)
	}
}

func TestCompleteAsksForTheRepositoryOfAHostWithoutAPerson(t *testing.T) {
	t.Parallel()

	asked := tied()
	delete(asked.Fields, "user")
	human := &person{answers: map[string]any{
		audioField: true, "repository": "alice/monad", "timeZone": "UTC",
	}}

	complete, askErr := New(human, &machine.Facts{}, "27.05", nil, aliceWith(nil)).
		Complete(t.Context(), asked, named("workstation"))
	if askErr != nil || complete["repository"] != "alice/monad" {
		t.Errorf("Complete() = %v, %v, want alice/monad", complete, askErr)
	}
}

func TestCompleteTakesTheNameOfAPersonAsAnotherText(t *testing.T) {
	t.Parallel()

	author := &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"author": {Kind: schema.Text},
	}}
	human := &person{answers: map[string]any{"author": []string{"alice"}}}
	asking := New(human, &machine.Facts{}, "27.05", nil, known("alice"))

	complete, askErr := asking.Complete(t.Context(), author, nil)
	if askErr != nil || complete["author"] != "alice" {
		t.Errorf("Complete() = %v, %v, want the author alice", complete, askErr)
	}
}

func aliceWith(hosts []Host) Others {
	others := known()
	others.Hosts = func(_ context.Context, user string) ([]Host, error) {
		if user != "alice" {
			return nil, errHosts
		}

		return hosts, nil
	}

	return others
}

func known(names ...string) Others {
	return Others{People: names, Real: func(context.Context) ([]Person, error) {
		people := make([]Person, 0, len(names))
		for _, name := range names {
			people = append(people, Person{Name: name})
		}

		return people, nil
	}}
}

func answers() map[string]any {
	return map[string]any{
		"role": map[string]any{"workstation": map[string]any{
			"battery": false,
			"disks": map[string]any{
				"bulk": map[string]any{
					"device": bulkLink, "holds": []any{"ai", "data"}, "type": "hdd",
				},
				"main": map[string]any{"device": mainLink, "holds": make([]any, 0), "type": "nvme"},
			},
			"hibernation": true,
			"keyboards":   make(map[string]any),
		}},
		"stateVersion": "27.05",
		"timeZone":     "Europe/Zurich",
	}
}

func disk(t *testing.T, current map[string]any, name string) map[string]any {
	t.Helper()

	return inside(t, inside(t, workstation(t, current), "disks"), name)
}

func host() *schema.Field {
	choice := &schema.Field{Kind: schema.Choice, Values: []string{"nvme", "ssd", "hdd"}}
	disks := func(optional bool) *schema.Field {
		return &schema.Field{
			Kind:     schema.Group,
			Optional: optional,
			Fields: map[string]*schema.Field{
				"device": {Kind: schema.Text},
				"holds":  {Kind: schema.List, Values: []string{"ai", "data"}},
				"type":   choice,
			},
		}
	}

	return &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"role": {Kind: schema.Variant, Fields: map[string]*schema.Field{
			"workstation": {Kind: schema.Group, Fields: map[string]*schema.Field{
				"battery": {Kind: schema.Switch},
				"disks": {Kind: schema.Group, Fields: map[string]*schema.Field{
					"bulk": disks(true),
					"main": disks(false),
				}},
				"hibernation": {Kind: schema.Switch},
				"keyboards":   {Kind: "table"},
			}},
		}},
		"stateVersion": {Kind: schema.Text},
		"timeZone":     {Kind: schema.Text, Pattern: "UTC|[A-Z][a-z]+/[A-Z][a-z]+"},
	}}
}

func inside(t *testing.T, from map[string]any, name string) map[string]any {
	t.Helper()

	found, isGroup := from[name].(map[string]any)
	if !isGroup {
		t.Fatalf("%s is not a group: %v", name, from[name])
	}

	return found
}

func interviewer(t *testing.T, human *person) *Interview {
	t.Helper()

	zones := t.TempDir()
	if folderErr := os.Mkdir(filepath.Join(zones, "Europe"), 0o700); folderErr != nil {
		t.Fatal(folderErr)
	}
	zone := filepath.Join(zones, "Europe", "Zurich")
	if writeErr := os.WriteFile(zone, nil, 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}

	return New(human, &machine.Facts{Disks: []machine.Disk{
		{Links: []string{mainLink, otherLink}, Model: "Fast", Serial: true, Type: "nvme"},
		{Links: []string{bulkLink}, Model: "Slow", Type: "hdd"},
	}}, "27.05", map[string]string{"timeZone": zones}, Others{})
}

func named(role string) map[string]any {
	return map[string]any{"role": map[string]any{role: make(map[string]any)}}
}

func tied() *schema.Field {
	group := func(name string, field *schema.Field) *schema.Field {
		return &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{name: field}}
	}
	asked := user()
	asked.Fields["repository"] = &schema.Field{
		Description: "Where it updates from.", Kind: schema.Text, Pattern: "[a-z]+/[a-z]+",
	}
	asked.Fields["role"] = &schema.Field{Kind: schema.Variant, Fields: map[string]*schema.Field{
		cloudRole:     group("disk", &schema.Field{Kind: schema.Text, Pattern: "/dev/disk/.*"}),
		serverRole:    group("disks", &schema.Field{Kind: schema.Group}),
		"workstation": group("audio", &schema.Field{Kind: schema.Switch}),
	}}
	asked.Fields["timeZone"] = &schema.Field{Kind: schema.Text}

	return asked
}

func user() *schema.Field {
	return &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"user": {Kind: schema.Text, Pattern: "[a-z]+"},
	}}
}

func workstation(t *testing.T, current map[string]any) map[string]any {
	t.Helper()

	return inside(t, inside(t, current, "role"), "workstation")
}
