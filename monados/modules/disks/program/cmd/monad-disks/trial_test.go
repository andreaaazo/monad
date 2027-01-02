// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	addKey    = "typed | cryptsetup luksAddKey /disk/e-part3 -"
	addLarge  = "btrfs device add /dev/mapper/large-4 /persist/large"
	addFast   = "mdadm /dev/md_fast --add-spare /dev/dm-9"
	addSystem = "mdadm /dev/md_system --add-spare /dev/dm-8"
	askKey    = "systemd-ask-password -n --timeout=0 Recovery passphrase of this server:"
	closeFast = "dmsetup remove --retry integrity-fast-4"
	convert   = "btrfs balance start -mconvert=raid1c3,soft /persist/large"
	disks     = `{"disks": [{"start": "/boot/esp-0"}, {"device": "/disk/e",
		"table": "--new=2", "start": "/boot/esp-4", "partitions": {"esp": "/disk/e-part1"},
		"format": ["make e"]}], "systemSize"`
	growFast   = "mdadm --grow /dev/md_fast --raid-devices=3"
	growSystem = "mdadm --grow /dev/md_system --raid-devices=3"
	largest    = "Partition size: 256000 sectors (1000.0 MiB)\n"
	keyOpens   = "typed | cryptsetup open --test-passphrase --key-file=- /dev/md_system"
	nameE      = "read | systemd-escape --path --template=systemd-fsck@.service /disk/e-part1"
	newFast    = "sys/block/md_fast/md/dev-dm-9/"
	newSystem  = "sys/block/md_system/md/dev-dm-8/"
	newLarge   = btrfs + "devices/dm-9"
	mountE     = "systemctl start /boot/esp-4"
	reload     = "systemctl daemon-reload"
	partitions = divides + "--new=2 /disk/e"
	settled    = "udevadm settle --timeout=120"
	drawn      = divides + "--new=2 --partition-guid=1:e1 /disk/e"
	drawnAgain = divides + "--clear --new=2 --partition-guid=1:e1 /disk/e"
	divides    = "udevadm lock --timeout=120 --device=/disk/e sgdisk "
	mark       = "\xfc\x4e\x2b\xa9\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00ours, all of it."
	ours       = "6f757273-2c20-616c-6c20-6f662069742e"
	leftOut    = "integrity-system-4 was left out of md_system, and may hold writes that it " +
		"lacks: restart, and if it stays out monad-disks status says what to do\n"
	readable    = "monad-disk-readable /disk/e"
	readable2   = "monad-disk-readable /disk/e-part2"
	readable3   = "monad-disk-readable /disk/e-part3"
	readFast    = "monad-disk-readable /dev/dm-9"
	readSystem  = "monad-disk-readable /dev/dm-8"
	relocated   = "Done, had to relocate 3 out of 5 chunks\n"
	signed1     = "wipefs --noheadings --output TYPE /disk/e-part1"
	signed2     = "wipefs --noheadings --output TYPE /disk/e-part2"
	signed3     = "wipefs --noheadings --output TYPE /disk/e-part3"
	random      = "proc/sys/kernel/random/uuid"
	signatures  = "wipefs --noheadings --output TYPE /disk/e"
	stopE       = "systemctl stop /boot/esp-4 systemd-fsck@e.service"
	spreadData  = "btrfs balance start -d /persist/large"
	asksTrial   = "read | /" + boots + " stays"
	boots       = "etc/monad-disks/start-program"
	takeFast    = "mdadm /dev/md_fast --remove /dev/dm-9"
	tryFast     = "sgdisk --pretend --new=2 --info=3 /disk/e"
	trySystem   = "sgdisk --pretend --new=2 --info=2 /disk/e"
	againFast   = "sgdisk --pretend --clear --new=2 --info=3 /disk/e"
	againSystem = "sgdisk --pretend --clear --new=2 --info=2 /disk/e"
	unreadLeg   = "/disk/e-part2, of md_system, cannot be read, and nothing was written to it: " +
		"a step failed\n"
	toFinish = "\nthis run has ended its copies, but the start partition of the new disk is " +
		"not mounted: run sudo systemctl daemon-reload && sudo " + mountE + "\n" +
		"Keep any disk it replaces until monad-disks status exits 0\n"
	warning = "A monadOS from before /disk/e was declared starts without it: an older one of the " +
		"start menu, or one that nh writes once you type monad-boot without. The data of its " +
		"sets may stay unmounted, as its monad-disks status says: they are still there. To go " +
		"back, when nh brought the older one, run nh os test on the commit that declares the " +
		"disk, then nh os switch over a new connection from another machine; then sudo " +
		"systemctl reboot, and choose nothing in the menu. The disk enters its sets again by " +
		"itself, which can take hours; if status still names it, see monad-disks --help.\n"
)

var errStep = errors.New("a step failed")

type trial struct {
	asked   string
	breaks  string
	busy    error
	changed map[string]string
	cut     string
	lost    error
	hangs   string
	large   string
	effects map[string]map[string]string
	prints  map[string]string
	fails   string
	holder  string
	how     error
	unheld  error
	later   map[string]string
	layout  string
	old     string
	slots   map[int]string
	letGo   map[int]string
	gone    []string
	late    time.Duration
	takes   time.Duration
	leaves  time.Duration
	size    int
	times   int
	pace    time.Duration
	met     sets.Met
	ended   bool
	heard   bool
}

type gift struct {
	want  []string
	trial trial
}

func TestTheFakeKernelChangesOnlyBetweenReads(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		root := t.TempDir()
		for range 20 {
			becomes(t, root, map[string]string{"state": "spare"}, 0)
			becomes(t, root, map[string]string{"state": "in_sync"}, time.Second)
			for _, want := range []string{"spare\n", "in_sync\n"} {
				time.Sleep(time.Second)
				state, readErr := fs.ReadFile(os.DirFS(root), "state")
				if readErr != nil || string(state) != want {
					t.Fatalf("the state is %q, %v, want %q", state, readErr, want)
				}
			}
		}
	})
}

func attempt(t *testing.T, test *trial) (code int, text string, seen []string) {
	t.Helper()

	root := machine(t, test)
	ctx, cancel := context.WithTimeout(t.Context(), cmp.Or(test.leaves, 3*time.Hour))
	defer cancel()
	becomes(t, root, test.later, test.late)
	effects, prints, lock := outcomes(test), printed(test), &sync.Mutex{}
	step := func(ctx context.Context, given string, words ...string) (string, error) {
		lock.Lock()
		defer lock.Unlock()
		line := strings.TrimPrefix(given+" | "+strings.Join(words, " "), " | ")
		seen = append(seen, line)
		if line == test.cut {
			cancel()
		}
		if test.stops(seen, line) {
			return "", cmp.Or(test.how, errStep)
		}
		if line == test.breaks {
			return "", errStep
		}
		test.waits(ctx, lock, line)
		if ctx.Err() != nil {
			return prints[line], ctx.Err()
		}
		late := time.Duration(0)
		if strings.Contains(line, "--grow") {
			late = test.late
		}
		line = repeated(seen, line, prints)
		becomes(t, root, effects[line], late)
		becomes(t, root, keptBy(given, words), 0)

		return test.says(given, words, prints, line)
	}
	text, code = run(ctx, test.words(), &sets.Host{
		Files: os.DirFS(root), Now: test.clock(lock, &seen),
		Namer: test.names(namer(os.DirFS(root))), Scrub: scrubber(step, test.met),
		Hand: hander(step), Hide: hider(step),
		Empty: func() error {
			_, failure := step(ctx, "", untyped)

			return failure //nolint:wrapcheck // The program sees it as the kernel gives it.
		},
		Claim:   func(string) error { return test.busy },
		Compare: comparer(step),
		Ask: func(ctx context.Context, words ...string) (string, error) {
			return step(ctx, "", words...)
		},
		Left:  wordIn(os.DirFS(root)),
		Read:  test.reads(step),
		Probe: runner(step),
		Run:   runner(step),
		Say:   sayer(lock, &seen),
		Self:  func() (string, error) { return "/self", test.lost },
		Take:  turns(t, test),
	}, 0)
	test.goesOn(t)

	return code, unscrubbed(text), inOrder(seen)
}

// asksFirst puts each question beside the first: return-disks asks all of them before it goes on.
func asksFirst(lines []string) []string {
	asks := func(line string) bool { return strings.HasPrefix(line, backs) }
	first := slices.IndexFunc(lines, asks)
	if first < 0 {
		return lines
	}
	var questions, rest []string
	for _, line := range lines {
		if asks(line) {
			questions = append(questions, line)
		} else {
			rest = append(rest, line)
		}
	}

	return inOrder(slices.Concat(rest[:first], questions, rest[first:]))
}

// inOrder puts the questions that were asked at once in the order of the disks and of their sets.
func inOrder(seen []string) []string {
	place := func(line string) int {
		return strings.Index("405123", strings.TrimPrefix(line, backs))
	}
	for start := range seen {
		asked := slices.IndexFunc(seen[start:], func(line string) bool {
			return !strings.HasPrefix(line, backs)
		})
		if asked < 0 {
			asked = len(seen) - start
		}
		slices.SortStableFunc(seen[start:start+asked], func(one, other string) int {
			return cmp.Compare(place(one), place(other))
		})
	}

	return seen
}

// runner starts no command after a stop, as os/exec does.
func runner(step sets.Runner) sets.Runner {
	return func(ctx context.Context, given string, words ...string) (string, error) {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		return step(ctx, given, words...)
	}
}

func sayer(lock *sync.Mutex, seen *[]string) func(message ...any) {
	return func(message ...any) {
		lock.Lock()
		defer lock.Unlock()
		*seen = append(*seen, fmt.Sprint(message...))
	}
}

func (test *trial) clock(lock *sync.Mutex, seen *[]string) func() time.Time {
	return func() time.Time {
		lock.Lock()
		defer lock.Unlock()
		parts := slices.DeleteFunc(slices.Clone(*seen), func(line string) bool {
			return !strings.HasPrefix(line, "scrub ")
		})

		return today().Add(time.Duration(len(parts)) * test.pace)
	}
}

func (test *trial) goesOn(t *testing.T) {
	t.Helper()

	if test.hangs == "" {
		return
	}
	synctest.Wait()
	if !test.ended {
		t.Error("a question goes on once nobody waits for it, and writes when the disk wakes")
	}
}

func (test *trial) mute(line string) bool {
	return test.hangs != "" && strings.HasPrefix(line, test.hangs)
}

// reads keeps the question to what starts the server only for a test of it.
func (test *trial) reads(step sets.Runner) sets.Runner {
	return func(ctx context.Context, _ string, words ...string) (string, error) {
		if !test.heard && "read | "+strings.Join(words, " ") == asksTrial {
			return "", nil
		}

		return step(ctx, "read", words...)
	}
}

// stops takes the commands that fail one a line.
func (test *trial) stops(seen []string, line string) bool {
	return strings.Contains("\n"+test.fails+"\n", "\n"+line+"\n") &&
		(test.times == 0 || test.times >= times(seen, line))
}

func becomes(t *testing.T, root string, files map[string]string, late time.Duration) {
	t.Helper()

	if late > 0 && len(files) > 0 {
		time.AfterFunc(late, func() {
			synctest.Wait()
			becomes(t, root, files, 0)
		})

		return
	}
	for name, content := range files {
		place(t, filepath.Join(root, name), content)
	}
}

func copied() string {
	return strings.NewReplacer(
		`{"systemSize"`, strings.Replace(disks, `["make e"]`, `["make e"], "writeMostly": true`, 1),
		`"/disk/b-part4"}`, `"/disk/b-part4"}, {"name": "integrity-fast-4",
			"disk": "/disk/e", "partition": "/disk/e-part3"}, {"name": "integrity-fast-5",
			"disk": "/disk/f", "partition": "/disk/f-part3"}`,
		`"/disk/b-part2"}`, `"/disk/b-part2"}, {"name": "integrity-system-4",
			"disk": "/disk/e", "partition": "/disk/e-part2"}`,
	).Replace(declared)
}

func gives(t *testing.T, gifts map[string]*gift) {
	t.Helper()

	for name, test := range gifts {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			done := map[string]string{
				"join": joined + warning, "replace": renewed,
			}[test.trial.words()[0]]
			joins(t, &test.trial, 0, "/disk/e"+done, test.want)
			test.want = append(test.want, reload, mountE)
			for place, line := range test.want {
				said := strings.Contains(line, "was last written")
				if slices.Index(test.want, line) == place && !said {
					stops(t, test, place)
				}
			}
		})
	}
}

func joins(t *testing.T, test *trial, want int, text string, lines []string) {
	t.Helper()

	if strings.HasPrefix(text, "/disk/e") || strings.Contains(text, oneCopy) {
		lines = slices.Concat(lines, []string{reload, mountE})
	}
	if test.asked == "return-disks" {
		lines = asksFirst(lines)
	}
	code, said, seen := attempt(t, test)
	if code != want || said != text || !slices.Equal(seen, lines) {
		t.Errorf("run() = %d, %q, %q, want %d, %q, %q", code, said, seen, want, text, lines)
	}
}

func opened(more map[string]string) map[string]string {
	files := map[string]string{
		"sys/class/block/dm-8/dm/name":     "integrity-system-4",
		"sys/class/block/dm-9/dm/name":     "integrity-fast-4",
		"sys/class/block/dm-8/slaves/sde2": "", "sys/class/block/dm-9/slaves/sde3": "",
		"sys/class/block/sde2/size": "2048000", "sys/class/block/sde3/size": "2048000",
		"dev/dm-8": leg("none"), "dev/dm-9": leg("none"),
	}
	maps.Copy(files, more)

	return files
}

func leg(head string) string {
	return strings.Repeat("\x00", 4096) + head + strings.Repeat("\x00", 32*min(1, len(head)))
}

func outcomes(test *trial) map[string]map[string]string {
	effects := map[string]map[string]string{
		"make e":   opened(nil),
		addFast:    {newFast + "state": "spare", newFast + "slot": "none"},
		addLarge:   {newLarge: ""},
		addSystem:  {newSystem + "state": "spare", newSystem + "slot": "none"},
		growFast:   {newFast + "slot": "2"},
		growSystem: {newSystem + "slot": "2"},
		mountE:     {"disk/e-part1": "->../dev/sde1"},
	}
	if test.layout == spread() {
		effects["make e"] = unlocked(nil)
	}
	maps.Copy(effects, test.effects)

	return effects
}

func refuses(t *testing.T, test *trial, want int, text string) {
	t.Helper()

	code, said, seen := attempt(t, test)
	if code != want || said != "monad-disks: "+text {
		t.Errorf("run() = %d, %q, want %d, %q", code, said, want, text)
	}
	for _, line := range seen {
		if !slices.Contains([]string{
			readable, readFast, readSystem, signatures, trySystem, tryFast, closeFast,
			askKey, keyOpens, reach, leave,
		}, line) && !strings.HasPrefix(line, "read | mdadm --examine ") {
			t.Errorf("run() ran %q before it refused with %q", line, text)
		}
	}
}

func spare() string {
	first := `"spares": [{"name": "integrity-system-4", "disk": "/disk/e",
			"partition": "/disk/e-part2"},`

	return strings.NewReplacer(`{"systemSize"`, disks, `"spares": [`, first).Replace(declared)
}

func spread() string {
	return strings.NewReplacer(
		`["make e"]`, `["make e"], "recovery": "cryptsetup luksAddKey /disk/e-part3 -"`,
		`"raid1"`, `"raid1c3"`, `"/disk/c-part3"}`, `"/disk/c-part3"},
			{"name": "large-4", "disk": "/disk/e", "partition": "/disk/e-part3",
				"unlock": "unlock-large-4.service"}`,
	).Replace(spare())
}

func times(seen []string, line string) int {
	return len(slices.DeleteFunc(slices.Clone(seen), func(one string) bool { return one != line }))
}

// turns gives the turn of the disks once: a program lets it go before it asks again, and at its
// end. It keeps which keys opened the system then.
func turns(t *testing.T, test *trial) func() (func() error, string, error) {
	t.Helper()

	held := false
	t.Cleanup(func() {
		if held {
			t.Error("run() keeps the turn that it took")
		}
	})

	return func() (func() error, string, error) {
		if test.holder != "" || test.unheld != nil {
			return nil, test.holder, test.unheld
		}
		if held {
			t.Error("run() asks for a turn that it holds")
		}
		held = true

		return func() error {
			held, test.letGo = false, maps.Clone(test.slots)

			return nil
		}, "", nil
	}
}

func unlocked(more map[string]string) map[string]string {
	files := opened(map[string]string{"sys/class/block/dm-9/dm/name": "large-4"})
	maps.Copy(files, more)

	return files
}

func namer(files fs.FS) sets.Namer {
	return func(mount, device string) (name string, size int) {
		mounts, readErr := fs.ReadFile(files, "proc/self/mountinfo")
		if readErr != nil || !strings.Contains(string(mounts), " "+mount+" ") {
			return "dm-1", 0
		}

		return named(mount, device)
	}
}

func printed(test *trial) map[string]string {
	prints := map[string]string{
		nameE:      "systemd-fsck@e.service\n",
		askKey:     "typed",
		convert:    relocated,
		spreadData: relocated,
		tryFast:    largest,
		trySystem:  largest,
		againFast:  largest, againSystem: largest,
		emptied:  relocated,
		mirrored: relocated,
		advanced: relocated,
		listed:   chunks("Metadata", "Data", "System"),
	}
	maps.Copy(prints, test.prints)

	return prints
}

func machine(t *testing.T, test *trial) string {
	t.Helper()

	files := map[string]string{
		layout: test.layout, "disk/e": "->../dev/sde", "sys/class/block/sdf/sdf1": "",
		"dev/disk/by-partuuid/5d4b": "->../../sdf1",
		"disk/e-part2":              "->../dev/sde2", "disk/e-part3": "->../dev/sde3",
		"sys/class/block/sde/queue/logical_block_size": "4096",
		random: "e1",
	}
	if test.layout == "" {
		files[layout] = copied()
	}
	maps.Copy(files, test.changed)
	gone := slices.Clone(test.gone)
	if test.changed["disk/e-part1"] == "" {
		gone = append(gone, "disk/e-part1")
	}

	return tree(t, files, gone...)
}

func stops(t *testing.T, test *gift, place int) {
	t.Helper()

	failing := test.trial
	failing.fails = test.want[place]
	code, text, seen := attempt(t, &failing)
	said, least, after := errStep.Error(), 65, []string{failing.fails, leave}
	if place >= len(test.want)-2 {
		said, least = said+toFinish+warning, 70
	}
	if failing.fails == leave {
		after = test.want[place:]
	}
	if code < least || !strings.Contains(text, said) || len(seen) <= place ||
		!slices.Equal(seen[:place+1], test.want[:place+1]) ||
		slices.ContainsFunc(seen[place+1:], func(line string) bool {
			return failing.fails == reach || !slices.Contains(after, line)
		}) {
		t.Errorf("run() = %d, %q after %q, want it to stop at %q", code, text, seen, failing.fails)
	}
}

// waits lets the other commands go on meanwhile.
func (test *trial) waits(ctx context.Context, lock *sync.Mutex, line string) {
	lock.Unlock()
	if strings.HasPrefix(line, "scrub ") {
		time.Sleep(test.takes)
	}
	if test.mute(line) {
		<-ctx.Done()
	}
	lock.Lock()
	test.ended = test.ended || test.mute(line)
}

func (test *trial) words() []string {
	switch {
	case test.asked != "":
		return strings.Fields(test.asked)
	case test.old == "":
		return []string{"join", "/disk/e"}
	default:
		return []string{"replace", test.old, "/disk/e"}
	}
}
