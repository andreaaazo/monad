// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package interview

import (
	"context"
	"errors"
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
	bulkLink  = "/dev/disk/by-id/wwn-2"
	mainLink  = "/dev/disk/by-id/nvme-eui.1"
	otherLink = "/dev/disk/by-id/nvme-Other"
)

var errAsked = errors.New("nothing should be asked")

type person struct {
	answers map[string]any
	asked   []string
	offered []string
	said    []string
}

func (human *person) Choose(_ context.Context, question string, options []string) (int, error) {
	human.offered = options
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
	_ context.Context, question string, _ []string, _ int,
) ([]int, error) {
	answer, askErr := human.answer(question)
	positions, isList := answer.([]int)
	if !isList {
		return nil, errors.Join(askErr, errAsked)
	}

	return positions, nil
}

func (human *person) Confirm(_ context.Context, question string) (bool, error) {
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

	return nil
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
	human := &person{answers: map[string]any{
		"role.workstation.battery":           true,
		"role.workstation.disks.main.device": "Fast",
		"role.workstation.disks.main.type":   true,
	}}

	complete, askErr := interviewer(t, human).Complete(t.Context(), host(), current)
	if askErr != nil || !reflect.DeepEqual(complete, answers()) {
		t.Fatalf("Complete() = %v, %v", complete, askErr)
	}
	if len(human.said) != 1 || !strings.Contains(human.said[0], "nvme-gone") {
		t.Fatalf("Complete() said %q", human.said)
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
	disk(t, current, "bulk")["device"] = mainLink
	human := &person{answers: map[string]any{
		"role.workstation.disks.bulk.device": "Fast",
	}}

	_, askErr := interviewer(t, human).Complete(t.Context(), host(), current)
	if !errors.Is(askErr, errAsked) {
		t.Fatalf("Complete() = %v, want the first disk not to be offered", askErr)
	}
}

func TestCompleteStopsWithoutADisk(t *testing.T) {
	t.Parallel()

	facts := &machine.Facts{}
	human := &person{answers: map[string]any{"role": "workstation"}}

	_, askErr := New(human, facts, "27.05", nil, nil).Complete(t.Context(), host(), nil)
	if !errors.Is(askErr, errNoDisk) {
		t.Fatalf("Complete() = %v, want %v", askErr, errNoDisk)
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
			asking := New(human, &machine.Facts{}, "27.05", nil, trial.people)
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

	for name, want := range map[string]error{"bob": errTaken, "Carol": errPattern} {
		human := &person{answers: map[string]any{"user": []string{"someone new", name}}}
		asking := New(human, &machine.Facts{}, "27.05", nil, []string{"alice", "bob"})

		_, askErr := asking.Complete(t.Context(), user(), nil)
		if !errors.Is(askErr, want) {
			t.Errorf("Complete() with %q = %v, want %v", name, askErr, want)
		}
	}
}

func TestCompleteTakesTheNameOfAPersonAsAnotherText(t *testing.T) {
	t.Parallel()

	author := &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"author": {Kind: schema.Text},
	}}
	human := &person{answers: map[string]any{"author": []string{"alice"}}}
	asking := New(human, &machine.Facts{}, "27.05", nil, []string{"alice"})

	complete, askErr := asking.Complete(t.Context(), author, nil)
	if askErr != nil || complete["author"] != "alice" {
		t.Errorf("Complete() = %v, %v, want the author alice", complete, askErr)
	}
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
		{Links: []string{mainLink, otherLink}, Model: "Fast", Type: "nvme"},
		{Links: []string{bulkLink}, Model: "Slow", Type: "hdd"},
	}}, "27.05", map[string]string{"timeZone": zones}, nil)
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
