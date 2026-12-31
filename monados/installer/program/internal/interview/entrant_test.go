// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package interview

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	aliceKey    = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5"
	aliceNumber = "SHA256:RRqJb4/6LI0xpmZMqGo40MngrHZ8iQQ24FK3VilP45U"

	entrantMenu = `
user
Who enters.
They enter from their own computer, with an SSH key and no password.
Compare the number of the key with the one that this command gives there:
  ssh-keygen -l -f ~/.ssh/id_ed25519.pub
`

	nobodyWords = "user: nobody here can enter a server:" +
		` no real person has an SSH key.
On your PC:
1. If you have no key, make one: ssh-keygen -t ed25519
2. In people/<your name>/person.nix write the first two words of the .pub file it made,
   between the braces of the file: { sshKeys.laptop = "ssh-ed25519 AAAA..."; }
3. Build the ISO again, and write it on this stick`
)

func TestCompleteOffersToAServerWhoHasAKeyWithItsNumber(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{userField: "alice"}}
	complete, askErr := entering(t, human,
		Person{Name: "bob"},
		Person{Name: "alice", Keys: map[string]string{
			"phone": aliceKey + " alice@phone", "laptop": aliceKey,
		}},
	)
	if askErr != nil || complete[userField] != "alice" {
		t.Errorf("Complete() = %v, %v, want alice", complete, askErr)
	}
	want := []string{"alice, laptop " + aliceNumber + ", phone " + aliceNumber}
	if !slices.Equal(human.offered, want) {
		t.Errorf("Complete() offered %q, want %q", human.offered, want)
	}
	if human.menu != entrantMenu {
		t.Errorf("Complete() asked %q, want %q", human.menu, entrantMenu)
	}
}

func TestCompleteLetsInWhoTheOwnerChose(t *testing.T) {
	t.Parallel()

	keys := map[string]string{"laptop": aliceKey}
	people := []Person{{Name: "alice", Keys: keys}, {Name: "bob"}, {Name: "carol", Keys: keys}}
	for _, name := range []string{"alice", "carol"} {
		human := &person{answers: map[string]any{userField: name}}
		complete, askErr := entering(t, human, people...)
		if askErr != nil || complete[userField] != name {
			t.Errorf("Complete() = %v, %v, want %s", complete, askErr, name)
		}
	}
}

func TestCompleteShowsTheKeyOfWhoIsInTheHostFile(t *testing.T) {
	t.Parallel()

	keys := map[string]string{"laptop": aliceKey}
	human := &person{}
	complete, askErr := into(t, human, serverRole, map[string]any{userField: "carol"},
		Person{Name: "alice", Keys: keys}, Person{Name: "carol", Keys: keys})
	if askErr != nil || complete[userField] != "carol" || human.asked != nil {
		t.Errorf("Complete() = %v, %v after %q, want carol", complete, askErr, human.asked)
	}
	want := []string{"\nuser: carol, laptop " + aliceNumber + entrantMenu[17:]}
	if !slices.Equal(human.said, want) {
		t.Errorf("Complete() said %q, want %q", human.said, want)
	}

	_, askErr = into(t, human, serverRole, map[string]any{userField: "bob"},
		Person{Name: "alice", Keys: keys}, Person{Name: "bob"})
	if !errors.Is(askErr, errClosed) || human.asked != nil ||
		!strings.HasSuffix(askErr.Error(), "\n3. "+isoStep) {
		t.Errorf("Complete() = %v after %q, want %v", askErr, human.asked, errClosed)
	}
}

func TestCompleteStopsWhenNobodyCanEnterAServer(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		cause error
		keys  map[string]string
		told  string
	}{
		"nobody has a key": {cause: errNobody, told: nobodyWords},
		"a key has no content": {
			cause: errKey, keys: map[string]string{"laptop": "ssh-ed25519"},
			told: "user: sshKeys.laptop of alice is not an SSH key",
		},
		"a key is cut short": {
			cause: errKey, keys: map[string]string{"laptop": aliceKey[:50]},
			told: "user: sshKeys.laptop of alice is not an SSH key: illegal base64",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			human := &person{}
			_, askErr := entering(t, human, Person{Name: "alice", Keys: trial.keys})
			if !errors.Is(askErr, trial.cause) || human.asked != nil {
				t.Errorf("Complete() = %v after %q, want %v", askErr, human.asked, trial.cause)
			}
			if !strings.HasPrefix(askErr.Error(), trial.told) {
				t.Errorf("Complete() = %v, want %s", askErr, trial.told)
			}
		})
	}
}

func TestCompleteStopsBeforeTheDisksOfAServerThatNobodyCanEnter(t *testing.T) {
	t.Parallel()

	for role, step := range map[string]string{cloudRole: pcStep, serverRole: isoStep} {
		human := &person{answers: map[string]any{"role": role}}
		_, askErr := New(human, ready(threeKinds()), "27.05", nil, known("bob")).
			Complete(t.Context(), everyRole(), nil)
		if !errors.Is(askErr, errNobody) || !strings.HasSuffix(askErr.Error(), "\n3. "+step) {
			t.Errorf("%s: Complete() = %v, want %v, up to %q", role, askErr, errNobody, step)
		}
		if !slices.Equal(human.asked, []string{"role"}) {
			t.Errorf("%s: Complete() went on, and asked %q", role, human.asked)
		}
	}
}

func TestCompleteStopsWhenItCannotReadThePeople(t *testing.T) {
	t.Parallel()

	others := known("alice")
	others.Real = func(context.Context) ([]Person, error) { return nil, errMute }
	human := &person{}
	_, askErr := New(human, &machine.Facts{}, "27.05", nil, others).
		Complete(t.Context(), user(), nil)
	if !errors.Is(askErr, errMute) || human.asked != nil {
		t.Errorf("Complete() = %v after %q, want %v", askErr, human.asked, errMute)
	}
}

func TestCompleteKeepsTheNameOfSomeoneInventedFromSomeoneNew(t *testing.T) {
	t.Parallel()

	others := known("alice")
	others.People = []string{"alice", "luke"}
	human := &person{answers: map[string]any{userField: []string{someoneNew, "luke"}}}
	_, askErr := New(human, &machine.Facts{}, "27.05", nil, others).
		Complete(t.Context(), user(), nil)
	if want := []string{someoneNew, "alice"}; !slices.Equal(human.offered, want) {
		t.Errorf("Complete() offered %q, want %q", human.offered, want)
	}
	if want := "\nuser\nWho uses it.\n"; human.menu != want {
		t.Errorf("Complete() offered them under %q, want %q", human.menu, want)
	}
	if !errors.Is(askErr, errTaken) {
		t.Errorf("Complete() = %v, want %v", askErr, errTaken)
	}
}

func TestCompleteNeverAsksForWhatTheInstallerWorksOut(t *testing.T) {
	t.Parallel()

	asked := &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"size": {Kind: schema.Worked},
	}}
	human := &person{}
	asking := New(human, &machine.Facts{}, "27.05", nil, Others{})
	if _, askErr := asking.Complete(t.Context(), asked, nil); !errors.Is(askErr, errWorked) {
		t.Errorf("Complete() = %v, want %v", askErr, errWorked)
	}

	written := map[string]any{"size": 512}
	complete, askErr := asking.Complete(t.Context(), asked, written)
	if askErr != nil || complete["size"] != 512 {
		t.Errorf("Complete() = %v, %v, want %v", complete, askErr, written)
	}
}

func entering(t *testing.T, human *person, people ...Person) (map[string]any, error) {
	t.Helper()

	return into(t, human, serverRole, nil, people...)
}

func into(
	t *testing.T, human *person, role string, written map[string]any, people ...Person,
) (map[string]any, error) {
	t.Helper()

	others := known()
	others.Real = func(context.Context) ([]Person, error) { return people, nil }
	asked := &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"role":    {Kind: schema.Variant, Fields: map[string]*schema.Field{role: {}}},
		userField: {Kind: schema.Text, Description: "Who enters."},
	}}
	current := named(role)
	maps.Copy(current, written)

	return New(human, ready(threeKinds()), "27.05", nil, others).
		Complete(t.Context(), asked, current)
}
