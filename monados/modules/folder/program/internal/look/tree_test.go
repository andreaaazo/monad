// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	noLine = "this machine has no network, or GitHub does not answer"
	hidden = "devices/.monad-folder-x.json"
	below  = "copied/door.nix"
)

// TestALockThatSomeoneElseMayHaveWrittenCountsForNothing is each lock of before, with a network,
// with none, with one that never answers, and with a release of which no machine can be made.
func TestALockThatSomeoneElseMayHaveWrittenCountsForNothing(t *testing.T) {
	t.Parallel()

	before, newest := trial.Lock("aaaa", 1), trial.Lock("bbbb", 2)
	broken := trial.Lock("BROKEN", 2)
	for name, story := range map[string]struct {
		trusted, newest, on, lock, revision, late string
		offline, endless                          bool
	}{
		"the newest": {trusted: before, newest: newest, on: before, lock: newest, revision: "bbbb"},
		"no network": {
			trusted: before, newest: newest, offline: true, lock: before, revision: "aaaa",
			late: noLine,
		},
		"no end": {
			trusted: before, newest: newest, endless: true, lock: before, revision: "aaaa",
			late: `Nix says of it: "the folder cannot be judged now: Nix did not end in 1s"`,
		},
		"no machine": {
			trusted: before, newest: broken, on: before, lock: before,
			revision: "aaaa", late: `Nix says of it: "bed does not evaluate: why"`,
		},
		"no input": {
			trusted: before, newest: `{"nodes":{"root":{}},"root":"root"}`, on: before,
			lock:     before,
			revision: "aaaa", late: "flake.nix takes no input named monad",
		},
		"none before": {newest: newest, lock: newest, revision: "bbbb"},
		"one of no monadOS before": {
			trusted: "{}", newest: newest, lock: newest, revision: "bbbb",
		},
		"none before, no machine": {
			newest: broken, lock: broken, revision: "BROKEN",
		},
		"none before, and no input": {late: "flake.nix takes no input named monad"},
		"none before, no network":   {newest: newest, offline: true, late: noLine},
	} {
		home := house(t, "desk", "bed")[0]
		home.stand.newest, home.stand.offline = story.newest, story.offline
		home.one.Limits.Wait, home.stand.silent = time.Second, story.endless
		home.Write(lock, trial.Lock("of the thief", 3))
		ground, err := home.one.Ground(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		home.stand.on = ""
		took, err := home.one.Renews(t.Context(), ground.Here, []byte(story.trusted))
		if err != nil || took.Late != story.late || home.stand.on != story.on {
			t.Errorf("%s: %+v, on %q: %v", name, took, home.stand.on, err)
		}
		if story.lock == "" {
			if took.State != "" || took.Release != nil {
				t.Errorf("%s: it gives %+v", name, took)
			}

			continue
		}
		if took.State == "" || home.Git("show", took.State+":"+lock) != story.lock ||
			took.Release.Revision != story.revision {
			t.Errorf("%s: it gives %+v", name, took)

			continue
		}
		if others := home.Git("diff", "--name-only", ground.Here, took.State); others != lock {
			t.Errorf("%s: it changes %s", name, others)
		}
	}
}

// TestAStopGivesNoLock is the owner who stops it while Nix looks for the newest.
func TestAStopGivesNoLock(t *testing.T) {
	t.Parallel()

	home := house(t, "desk")[0]
	ground, err := home.one.Ground(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	took, err := home.one.Renews(ctx, ground.Here, []byte(trial.Lock("aaaa", 1)))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("it gives %+v: %v", took, err)
	}
}

// TestTheGroundHoldsWhatALookLeavesOut is a file that the others have by a name of ours, one that
// the owner is writing, and one that they took away.
func TestTheGroundHoldsWhatALookLeavesOut(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "bed")[0]
	desk.has(map[string]string{hidden: "{}\n", below: "{ }\n"})
	desk.Write("notes", "half a word\n")
	desk.Delete(person)
	ground, err := desk.one.Ground(t.Context())
	if err != nil || ground.Last != desk.Git("rev-parse", shared) {
		t.Fatalf("it stands on %+v: %v", ground, err)
	}
	differs := desk.Git("diff", "--name-status", "--no-renames", ground.Last, ground.Here)
	if differs != "A\tnotes\nD\t"+person {
		t.Fatalf("it holds\n%s", differs)
	}
}

// TestTheFolderBecomesWhatItsOwnerApproved is a tree that takes back a word of the owner, an edit
// of another device and what a look leaves out, and one that leaves what the owner writes.
func TestTheFolderBecomesWhatItsOwnerApproved(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.has(map[string]string{hidden: "{}\n", below: "{ }\n"})
	desk.Write("notes", "half a word\n")
	desk.edits(person, "k1 = 1", "k1 = 10")
	last := desk.Git("rev-parse", shared)
	becomes := func(files map[string][]byte, whole bool) string {
		t.Helper()

		ground, err := desk.one.Ground(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		from := ground.Here
		if !whole {
			from = ground.Last
		}
		tree, err := desk.one.History.With(t.Context(), from, files)
		if err == nil {
			err = desk.one.Becomes(t.Context(), &look.Approval{
				Ground: *ground, State: tree, Subject: "desk keeps it", Whole: whole,
			})
		}
		if err != nil {
			t.Fatal(err)
		}

		return tree
	}
	tree := becomes(map[string][]byte{
		hidden: nil, below: nil, person: []byte(five), "flake.nix": []byte("{ mine }\n"),
	}, true)
	if desk.Git("rev-parse", shared+"^{tree}") != tree || desk.is(hidden) || desk.is("copied") ||
		desk.Read(person) != five || desk.Git("status", "--porcelain") != "" ||
		desk.Git("log", "-1", "--format=%s %P", shared) != "desk keeps it "+last ||
		!desk.Signed(shared, desk.Key) {
		t.Fatalf("the folder holds %v, and it is given\n%s", desk.all(), desk.Git("log", "-1",
			"--stat", shared))
	}
	bed.hears(desk)
	if bed.Read("notes") != "half a word\n" || !bed.holds("flake.nix", "mine") {
		t.Fatalf("bed holds %v", bed.all())
	}

	last = desk.Git("rev-parse", shared)
	becomes(nil, true)
	becomes(nil, false)
	if now := desk.Git("rev-parse", shared); now != last {
		t.Fatal("the same folder is a change")
	}
	desk.edits("notes", "half a", "one")
	becomes(map[string][]byte{"flake.nix": []byte("{ other }\n")}, false)
	if desk.Git("diff", "--name-only", shared+"~1", shared) != "flake.nix" ||
		desk.Read("notes") != "one word\n" || !desk.holds("flake.nix", "other") {
		t.Fatalf("the folder holds %v", desk.all())
	}
	becomes(map[string][]byte{"notes": []byte("half a word\n")}, true)
	if desk.Git("log", "-1", "--format=%s", shared) != "desk keeps it" ||
		desk.Git("rev-parse", shared+"~1") != last || desk.Read("notes") != "half a word\n" ||
		desk.Git("status", "--porcelain") != "" {
		t.Fatalf("with the edit alone taken back it holds %v", desk.all())
	}
}

// TestAFolderWithNoHistoryBecomesItToo is a new machine, which gives it to nobody yet.
func TestAFolderWithNoHistoryBecomesItToo(t *testing.T) {
	t.Parallel()

	desk := newcomer(t)
	ground, err := desk.one.Ground(t.Context())
	if err != nil || ground.Last != "" {
		t.Fatalf("it stands on %+v: %v", ground, err)
	}
	tree, err := desk.one.History.With(t.Context(), ground.Here, map[string][]byte{
		lock: []byte("newest\n"), lostHost: nil,
	})
	if err == nil {
		err = desk.one.Becomes(t.Context(), &look.Approval{
			Ground: *ground, State: tree, Subject: "desk keeps it", Whole: true,
		})
	}
	if err != nil || desk.Read(lock) != "newest\n" || desk.is("hosts/lost") || !desk.is(lost) {
		t.Fatalf("it holds %v: %v", desk.all(), err)
	}
}

// TestTellsWhatADeviceWrote is each file that its changes wrote, by each key that it ever had, and
// that is still there.
func TestTellsWhatADeviceWrote(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lost")
	desk, gone := homes[0], homes[1]
	gone.Write("notes/a", "of lost\n")
	gone.Write("notes/b", "of lost\n")
	gone.keeps()
	desk.hears(gone)
	desk.Write("mine", "of desk\n")
	desk.Delete("notes/b")
	desk.keeps()
	for want, keys := range map[string][]string{
		"notes/a": {gone.Key, "ssh-ed25519 A"}, "": {"ssh-ed25519 A"},
		"mine notes/a": {gone.Key, desk.Key},
	} {
		files, err := desk.one.Touched(t.Context(), shared, keys)
		files = slices.DeleteFunc(files, func(file string) bool {
			return file != "mine" && !strings.HasPrefix(file, "notes/")
		})
		if err != nil || strings.Join(files, " ") != want {
			t.Errorf("of %d keys it tells %q: %v", len(keys), files, err)
		}
	}
}

// has gives the folder and its history some files, as a device that is out may have left them.
func (home *home) has(files map[string]string) {
	home.tb.Helper()

	contents := make(map[string][]byte, len(files))
	for file, content := range files {
		contents[file] = []byte(content)
		home.Write(file, content)
	}
	tree, err := home.one.History.With(home.tb.Context(), shared, contents)
	if err != nil {
		home.tb.Fatal(err)
	}
	change := home.recorded(tree, shared)
	home.Git("update-ref", shared, change)
	home.Git("update-ref", "refs/heads/folder", change)
	home.Git("read-tree", change)
}
