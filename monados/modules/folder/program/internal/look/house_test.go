// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	five   = "k1 = 1;\n\n\nk2 = 2;\n\n\nk3 = 3;\n\n\nk4 = 4;\n\n\nk5 = 5;\n"
	shared = "refs/monad/folder"
)

// home is one device of a house.
type home struct {
	*trial.Device

	tb    testing.TB
	stand *machines
	one   *look.Look
	name  string
}

// copies gives a device the folder of another, as the stick does with its history.
func (home *home) copies(other *home) {
	home.tb.Helper()

	home.Git("fetch", "--quiet", "--update-head-ok", other.State+"/history",
		shared+":"+shared, shared+":refs/heads/folder")
	home.Git("reset", "--quiet", "--hard")
}

// crowds is a change that lets many devices in.
func (home *home) crowds(from, until int) string {
	home.tb.Helper()

	for place := from; place < until; place++ {
		blob := "\x00\x00\x00\vssh-ed25519\x00\x00\x00 " + fmt.Sprintf("%032d", place)
		home.Write(crowd(place), presents(home.tb,
			"ssh-ed25519 "+base64.StdEncoding.EncodeToString([]byte(blob))))
	}
	tip := home.signs(shared)
	home.Git("update-ref", "refs/heads/crowd", tip)

	return tip
}

// draft is where the content that the person had waits during an arrival.
func (home *home) draft() string {
	return filepath.Join(home.Folder, filepath.Dir(person), ".monad-folder-person.nix")
}

// edits changes words of a file.
func (home *home) edits(file, before, after string) {
	home.tb.Helper()

	content := home.Read(file)
	if !strings.Contains(content, before) {
		home.tb.Fatalf("%s: %s holds no %q:\n%s", home.name, file, before, content)
	}
	home.Write(file, strings.Replace(content, before, after, 1))
}

// fetched is when something was last written in what the other devices gave.
func (home *home) fetched() time.Time {
	home.tb.Helper()

	state, err := os.Stat(filepath.Join(home.State, "history", "refs", "devices"))
	if err != nil {
		home.tb.Fatal(err)
	}

	return state.ModTime()
}

// goes is keeps, whatever the looks say.
func (home *home) goes() {
	home.tb.Helper()

	home.switches()
	home.looks()
	home.looks()
}

// hears is a visit to each of the others, then a look.
func (home *home) hears(others ...*home) []notice.Notice {
	home.tb.Helper()

	for _, other := range others {
		home.Git("fetch", "--quiet", other.State+"/history", "+"+shared+":refs/devices/"+other.name)
	}

	return home.looks()
}

// holds says whether a file has the words.
func (home *home) holds(file, words string) bool {
	home.tb.Helper()

	return strings.Contains(home.Read(file), words)
}

// is says whether a file or a folder is there.
func (home *home) is(place string) bool {
	_, err := os.Stat(filepath.Join(home.Folder, place))

	return err == nil
}

// isAside says whether a version of the person that is kept apart has the words.
func (home *home) isAside(words string) bool {
	home.tb.Helper()

	return home.Git("log", "--format=%H", "-S"+words, "--all", "--", "people") != "" &&
		strings.Contains(home.Git("grep", "-e", words, "refs/monad/aside"), words)
}

// keeps is nh os switch, then the two looks after which a change leaves.
func (home *home) keeps() {
	home.tb.Helper()

	home.switches()
	home.looks()
	if said := others(home.looks()); len(said) > 0 {
		home.tb.Fatalf("%s: after the switch it says %+v", home.name, said)
	}
}

// left is each file that an arrival left beside the others.
func (home *home) left() string {
	home.tb.Helper()

	var left []string
	err := filepath.WalkDir(home.Folder, func(file string, _ os.DirEntry, err error) error {
		if strings.HasPrefix(filepath.Base(file), ".monad-folder-") {
			left = append(left, file)
		}

		return err
	})
	if err != nil {
		home.tb.Fatal(err)
	}

	return strings.Join(left, " ")
}

// lets is the word of the owner for another device.
func (home *home) lets(other *home) {
	home.tb.Helper()

	home.Write(device.Place(other.name), presents(home.tb, other.Key))
	home.means("a device of mine")
}

// looks is one look, and what it says.
func (home *home) looks() []notice.Notice {
	home.tb.Helper()

	if err := home.one.Once(home.tb.Context()); err != nil {
		home.tb.Fatalf("%s: %v", home.name, err)
	}
	said, err := notice.Read(filepath.Join(home.State, "notices.json"))
	if err != nil {
		home.tb.Fatal(err)
	}

	return said
}

// madeFrom is a new machine that starts from the folder of another, as its owner copies it.
func (home *home) madeFrom(other *home) {
	home.tb.Helper()

	for file := range strings.FieldsSeq(other.Git("ls-tree", "-r", "--name-only", shared)) {
		home.Write(file, other.Read(file))
	}
	home.Write("hosts/"+home.name+"/host.nix", home.name+"\n")
	home.looks()
	home.looks()
}

// means is a commit by hand, the yes of the owner.
func (home *home) means(why string) {
	home.tb.Helper()

	home.Git("add", "--force", "--all")
	home.Git("commit", "--quiet", "--message", why)
}

// mktree is a tree with these entries, whatever Git would say of them.
func (home *home) mktree(entries string) string {
	home.tb.Helper()

	made := exec.CommandContext(home.tb.Context(), "git", "mktree", "--missing")
	made.Dir = home.Folder
	made.Stdin = strings.NewReader(entries + "\n")
	tree, err := made.Output()
	if err != nil {
		home.tb.Fatal(err)
	}

	return strings.TrimSpace(string(tree))
}

// puts is the word of the owner that a device is out.
func (home *home) puts(other *home) {
	home.tb.Helper()

	home.Delete(device.Place(other.name))
	home.means("it is sold")
	home.keeps()
}

// recorded is a change of that state, with the key of the device.
func (home *home) recorded(tree string, parents ...string) string {
	home.tb.Helper()

	change, err := home.one.History.Record(home.tb.Context(), tree, "by hand", parents...)
	if err != nil {
		home.tb.Fatal(err)
	}

	return change
}

// saved keeps a device as it is now, and gives back what makes it so again.
func (home *home) saved(t *testing.T) (again func()) {
	t.Helper()

	kept, held := t.TempDir(), home.stand.kept
	places := map[string]string{"folder": home.Folder, "state": home.State}
	for name, place := range places {
		if err := os.CopyFS(filepath.Join(kept, name), os.DirFS(place)); err != nil {
			t.Fatal(err)
		}
	}

	return func() {
		home.one.Step, home.stand.kept = nil, held
		for name, place := range places {
			err := errors.Join(os.RemoveAll(place),
				os.CopyFS(place, os.DirFS(filepath.Join(kept, name))))
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

// saves is an editor that opened the person before anything came: it writes what it holds,
// with these words, whatever the file says now.
func (home *home) saves(words ...string) {
	home.tb.Helper()

	home.Write(person, strings.NewReplacer(words...).Replace(five))
}

// shell types what stands at the end of a text, as an owner who copies it.
func (home *home) shell(text, before string) string {
	return home.Shell(text[strings.Index(text, before)+len(before):])
}

// signs makes a change of what the folder holds, whatever the looks would say of it.
func (home *home) signs(parents ...string) string {
	home.tb.Helper()

	tree, err := home.one.History.Here(home.tb.Context())
	if err != nil {
		home.tb.Fatal(err)
	}

	return home.recorded(tree, parents...)
}

// switches is nh os switch alone.
func (home *home) switches() {
	home.tb.Helper()

	kept, err := home.stand.Builds(home.tb.Context(), home.Folder, home.name)
	if err != nil {
		home.tb.Fatal(err)
	}
	home.stand.kept = kept
}

// tells gives a change to another device, whatever the first device gives the others.
func (home *home) tells(other *home, change string) {
	home.tb.Helper()

	other.Git("fetch", "--quiet", home.State+"/history", "+"+change+":refs/devices/"+home.name)
}

// types is the owner who copies the line with which a notice ends.
func (home *home) types(said []notice.Notice) {
	home.tb.Helper()

	if len(said) != 1 {
		home.tb.Fatalf("there is no one line to type: %+v", said)
	}
	_, line, isLine := strings.Cut(said[0].Text, "type in the folder: git ")
	if !isLine {
		home.tb.Fatalf("there is no line to type: %+v", said)
	}
	home.Git(strings.Fields(line)...)
}

// without is a change with these parents that takes a device and its machine out of the folder.
func (home *home) without(name string, parents ...string) string {
	home.tb.Helper()

	tree := home.Git("ls-tree", shared)
	for folder, entry := range map[string]string{"devices": name + ".json", "hosts": name} {
		var left []string
		for line := range strings.Lines(home.Git("ls-tree", shared+":"+folder)) {
			if !strings.HasSuffix(strings.TrimSpace(line), "\t"+entry) {
				left = append(left, strings.TrimSpace(line))
			}
		}
		tree = strings.Replace(tree, home.Git("rev-parse", shared+":"+folder),
			home.mktree(strings.Join(left, "\n")), 1)
	}

	return home.recorded(home.mktree(tree), parents...)
}

// alike says whether two devices hold the same folder, and the same history of it.
func alike(one, other *home) bool {
	return one.Git("rev-parse", shared) == other.Git("rev-parse", shared) &&
		one.Git("status", "--porcelain") == "" && other.Git("status", "--porcelain") == ""
}

// crowd is where one of many devices that nobody owns is.
func crowd(place int) string { return device.Place("g" + strconv.Itoa(place)) }

// others is what a look says beyond who came in and who went.
func others(said []notice.Notice) []notice.Notice {
	return slices.DeleteFunc(said, func(one notice.Notice) bool { return one.Kind == notice.Came })
}

// enter gives a device its looks.
func enter(t *testing.T, one *trial.Device, name string) *home {
	t.Helper()

	stand := &machines{folder: one.Folder, tb: t}

	return &home{Device: one, name: name, stand: stand, tb: t, one: &look.Look{
		Folder: one.Folder, History: one.History(t, name, "git"), Host: name, Judge: stand,
		Own:    device.Device{Signs: one.Key},
		Limits: look.Limits{Hold: 50_000, Read: 10_000, Told: 5_000}, Run: t.TempDir(),
		State: one.State,
	}}
}

// house is devices that know each other, all alike.
func house(t *testing.T, names ...string) []*home {
	t.Helper()

	homes := make([]*home, 0, len(names))
	for _, name := range names {
		homes = append(homes, enter(t, trial.New(t), name))
	}
	first := homes[0]
	for file, content := range map[string]string{
		".gitignore": "*\n", "flake.nix": "{ }\n", lock: "lock 1\n", person: five,
	} {
		first.Write(file, content)
	}
	for _, home := range homes {
		first.Write("hosts/"+home.name+"/host.nix", home.name+"\n")
	}
	first.keeps()
	for _, home := range homes[1:] {
		first.lets(home)
	}
	first.keeps()
	for _, home := range homes[1:] {
		home.copies(first)
	}
	for _, home := range homes {
		home.keeps()
		known(home.Device)
	}

	return homes
}

// known is a day after the devices came in: no look says it any more.
func known(one *trial.Device) {
	if err := os.RemoveAll(filepath.Join(one.State, "came.json")); err != nil {
		panic(err)
	}
}

// presents is the file of a device.
func presents(tb testing.TB, key string) string {
	tb.Helper()

	content, err := (&device.Device{Signs: key}).Content()
	if err != nil {
		tb.Fatal(err)
	}

	return string(content)
}
