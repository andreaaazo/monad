// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestALongStepSaysEachMinuteThatItGoesOn(t *testing.T) {
	t.Parallel()

	for run, name := range map[string]string{
		"nix build": buildStep, "server give": "send the installer to the server",
		"server fill": "copy the system on the disk",
	} {
		synctest.Test(t, func(t *testing.T) {
			fake, human, paths := onPC(t)
			fake.watch = sleepsAt(run)
			_, installErr := installing(t, fake, human, paths, nil)
			checkMinutes(t, human, name, installErr)
		})
	}
	for run, name := range map[string]string{
		"nix build": buildStep, "server give": sendStep, "server fill": fillStep,
	} {
		synctest.Test(t, func(t *testing.T) {
			fake, human, paths := onPC(t)
			fake.watch = sleepsAt(run)
			_, mendErr := mendingFrom(t, fake, human, paths, nil)
			checkMinutes(t, human, name, mendErr)
		})
	}
	for run, test := range map[string]struct {
		act  act
		name string
	}{
		"/format":       {(*Installation).Begin, "format the disk"},
		"nixos-install": {(*Installation).Finish, installStep},
	} {
		synctest.Test(t, func(t *testing.T) {
			tried := onCloud(t, test.act, func(tried *attempt) { tried.fake.watch = sleepsAt(run) })
			checkMinutes(t, tried.human, test.name, tried.failure)
		})
	}
}

func TestTheInstallationOfAMendedServerSaysThatItGoesOn(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		server := onOwn(t, (*Installation).Mend, func(server *owned) {
			server.fake.watch = sleepsAt("nixos-install")
		})
		checkMinutes(t, server.human, installStep, server.failure)
	})
}

func TestAStepEndsWhenNobodyIsLeftToTell(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		human := &person{stop: &fault{turn: 1}}
		todo := &job{Installation: &Installation{person: human}}
		stepErr := todo.still(step{run: func(context.Context) error {
			time.Sleep(time.Hour)

			return nil
		}}).run(t.Context())
		if stepErr != nil || len(human.said) != 1 {
			t.Errorf("the step ends with %v, after %q", stepErr, human.said)
		}
	})
}

func checkMinutes(t *testing.T, human *person, name string, failure error) {
	t.Helper()

	told := slices.DeleteFunc(slices.Clone(human.said), func(said string) bool {
		return !strings.HasPrefix(said, "\nStill at ")
	})
	want := []string{fmt.Sprintf(goesOnFormat, name, 1), fmt.Sprintf(goesOnFormat, name, 2)}
	if failure != nil || !slices.Equal(told, want) {
		t.Errorf("of a long %q, it says %q, and ends with %v", name, told, failure)
	}
}

func sleepsAt(start string) func(run string) {
	left := 150 * time.Second

	return func(run string) {
		if strings.HasPrefix(run, start) {
			time.Sleep(left)
			left = 0
		}
	}
}
