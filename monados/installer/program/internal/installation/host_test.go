// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

type refusal struct {
	cause error
	said  string
}

func TestNothingStartsForAHostThatCannotBeInstalled(t *testing.T) {
	t.Parallel()

	invented := refusal{cause: errPlaceholder, said: hostNix + " says placeholder."}
	later := refusal{
		cause: errNotYet,
		said:  hostNix + " has the role server, which is right, and needs a newer USB stick,",
	}

	elsewhere := refusal{
		cause: errElsewhere,
		said:  hostNix + " has the role cloud. Do it from your PC, by the steps on the cloud",
	}

	for host, want := range map[string]refusal{
		`{"role": {"cloud": {}}}`:                        elsewhere,
		`{"role": {"cloud": null, "server": {}}}`:        elsewhere,
		`{"placeholder": true, "role": {"cloud": {}}}`:   invented,
		`{"placeholder": true}`:                          invented,
		`{"placeholder": "yes"}`:                         invented,
		`{"placeholder": null}`:                          invented,
		`{"placeholder": true, "role": {"server": {}}}`:  invented,
		`{"placeholder": false, "role": {"server": {}}}`: later,
		`{"role": {"server": {}, "workstation": {}}}`:    later,
	} {
		eachAction(t, host, func(t *testing.T, act func(*Installation) error) {
			t.Helper()

			fake, human, paths := trial(t)
			write(t, filepath.Join(paths.Working, hostNix), "the host")
			write(t, filepath.Join(paths.Working, hostKey), "the key")
			fake.answers = map[string]string{readNix + "the host": host}
			started := workstations(fake, human, paths)
			started.image.Schema.Fields["role"].NotYet = []string{"phone", "server"}

			failure := act(started)
			if !errors.Is(failure, want.cause) || !strings.Contains(failure.Error(), want.said) {
				t.Errorf("it gives %v, want %v, with %q", failure, want.cause, want.said)
			}
			if len(fake.ran) != 1 || human.said != nil || human.offered != nil {
				t.Errorf("it went on: it ran %q, and said %q", fake.ran, human.said)
			}
			keptKey(t, paths)
		})
	}
}

func TestNothingStartsForAHostOfSomeoneInventedOrUnreadable(t *testing.T) {
	t.Parallel()

	invented := refusal{
		cause: errPlaceholder,
		said:  aliceNix + " says placeholder, and " + hostNix + " names alice as its user.",
	}
	for person, tried := range map[string]struct {
		role string
		want refusal
	}{
		`{"placeholder": true}`:  {role: "server", want: invented},
		`{"placeholder": "yes"}`: {role: "workstation", want: invented},
		"broken": {
			role: "server", want: refusal{cause: errProgram, said: aliceNix},
		},
	} {
		eachAction(t, person, func(t *testing.T, act func(*Installation) error) {
			t.Helper()

			fake, human, paths := trial(t)
			write(t, filepath.Join(paths.Working, hostNix), "the host")
			write(t, filepath.Join(paths.Working, hostKey), "the key")
			write(t, filepath.Join(paths.Working, aliceNix), "the person")
			fake.answers = map[string]string{
				readNix + "the host": `{"role": {"` + tried.role + `": {}}, "user": "alice"}`,
			}
			if person != "broken" {
				fake.answers[readNix+"the person"] = person
			}

			checkRefusal(t, act(workstations(fake, human, paths)), tried.want)
			if len(fake.ran) != 2 || human.said != nil || human.offered != nil {
				t.Errorf("it went on: it ran %q, and said %q", fake.ran, human.said)
			}
			keptKey(t, paths)
		})
	}
}

func TestNothingStartsForAHostThatCannotBeRead(t *testing.T) {
	t.Parallel()

	for unreadable, isRight := range map[string]func(failure error) bool{
		hostNix: func(failure error) bool { return errors.Is(failure, errProgram) },
		hostNix + "/folder": func(failure error) bool {
			var pathErr *fs.PathError

			return errors.As(failure, &pathErr)
		},
	} {
		eachAction(t, unreadable, func(t *testing.T, act func(*Installation) error) {
			t.Helper()

			fake, human, paths := trial(t)
			write(t, filepath.Join(paths.Working, unreadable), "broken")
			write(t, filepath.Join(paths.Working, hostKey), "the key")

			failure := act(workstations(fake, human, paths))
			if !isRight(failure) || !strings.Contains(failure.Error(), checkHostStep) {
				t.Errorf("it gives %v, want it to stop at %q", failure, checkHostStep)
			}
			keptKey(t, paths)
		})
	}
}

func TestPrepareGoesOnWithAHostThatIsReal(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostNix), "the host")
	fake.answers[readNix+"the host"] = `{"placeholder": false, "stateVersion": "26.11"}`
	if failure := installer(fake, human, paths).Prepare(t.Context(), "trial"); failure != nil {
		t.Error(failure)
	}
}

func keptKey(t *testing.T, paths Paths) {
	t.Helper()

	if key := read(t, filepath.Join(paths.Working, hostKey)); key != "the key" {
		t.Errorf("the key of the host is now %q", key)
	}
}

func checkRefusal(t *testing.T, failure error, want refusal) {
	t.Helper()

	if !errors.Is(failure, want.cause) || !strings.Contains(failure.Error(), want.said) ||
		!strings.Contains(failure.Error(), checkHostStep) {
		t.Errorf("it gives %v, want %v, with %q", failure, want.cause, want.said)
	}
}

func eachAction(
	t *testing.T,
	name string,
	try func(t *testing.T, act func(*Installation) error),
) {
	t.Helper()

	for action, act := range map[string]func(*Installation) error{
		installAction: func(started *Installation) error {
			return started.Install(t.Context(), "trial")
		},
		prepareAction: func(started *Installation) error {
			return started.Prepare(t.Context(), "trial")
		},
	} {
		t.Run(action+" "+name, func(t *testing.T) {
			t.Parallel()
			try(t, act)
		})
	}
}
