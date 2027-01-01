// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

func TestPrepareWritesTheFilesAndStops(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	host := read(t, filepath.Join(paths.Working, hostNix))
	if host != header("")+"{ written = true; }\n" {
		t.Errorf("the host file is %q", host)
	}
	for _, run := range fake.ran {
		if strings.HasPrefix(run, "nix build") || strings.HasPrefix(run, "age-keygen") ||
			run == "/format" {
			t.Errorf("Prepare() ran %q", run)
		}
	}
	last := "trial is ready in " + paths.Working + ".\nTo install it: installer install trial"
	if human.said[len(human.said)-1] != last {
		t.Errorf("Prepare() ends with %q, want %q", human.said, last)
	}
}

func TestPrepareKeepsTheKeyOfTheHost(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostKey), "age1pq1kept\n")
	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	if content := read(t, filepath.Join(paths.Working, hostKey)); content != "age1pq1kept\n" {
		t.Errorf("key.pub is now %q", content)
	}
	if said := strings.Join(human.said, "\n"); strings.Contains(said, "Left out") {
		t.Errorf("Prepare() left out nothing, and said %q", said)
	}
}

func TestPrepareKeepsAHostThatIsRight(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	kept := "# kept\n\n{ stateVersion = \"26.11\"; }\n"
	write(t, filepath.Join(paths.Working, hostNix), kept)
	write(t, paths.Working+"/hosts/trial/facter.json",
		`{"hardware": {"cpu": [{"model": 1, "model_name": "Slow"}], "disk": [{"model": "Old"}]}}`)
	fake.answers["nix-instantiate"] = `{"stateVersion": "26.11"}`
	fake.unknown = `"owner", "wwid"`

	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	if host := read(t, filepath.Join(paths.Working, hostNix)); host != kept {
		t.Errorf("the host file is now %q", host)
	}
	wrote := read(t, paths.Working+"/hosts/trial/facter.json")
	if strings.Contains(wrote, serial) {
		t.Errorf("Prepare() wrote what the filter drops: %s", wrote)
	}
	said := strings.Join(human.said, "\n")
	for _, change := range []string{
		"- cpu: Slow", "- disk: Old", "+ cpu: New", "+ disk: Fast",
		"Left out of facter.json, because monadOS does not know whether they name the machine: " +
			"owner, wwid. Judge each in contracts/host/redact.nix of its code.",
		"+ camera: its name is left out on purpose, as it can hold a serial number; " +
			"its ids are [0bda 5689]",
		"+ usb: its name is left out on purpose, as it can hold a serial number; its ids are []",
	} {
		if !strings.Contains(said, change) {
			t.Errorf("%q is not in %q", change, said)
		}
	}
}

func TestPrepareAsksForThePersonOfANewHost(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	people := filepath.Join(carried(paths), peopleFolder)
	write(t, filepath.Join(people, "vader", personFile), "the person")
	write(t, filepath.Join(people, "luke", personFile), "invented")
	write(t, filepath.Join(people, "nobody"), "")
	fake.answers[readNix+"the person"] = `{}`
	fake.answers[readNix+"invented"] = `{"placeholder": true}`
	human.chooses, human.word = theLast, "alice"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	if want := []string{"vader", "someone new"}; !slices.Equal(human.offered, want) {
		t.Errorf("Prepare() offered %q, want %q", human.offered, want)
	}
	wrote := slices.DeleteFunc(slices.Clone(fake.ran), func(run string) bool {
		return !strings.Contains(run, "--raw") && !strings.HasPrefix(run, nixProgram+" eval")
	})
	if len(wrote) != 3 || !strings.HasPrefix(wrote[2], nixProgram) ||
		!strings.Contains(wrote[0], `--argstr host {"role":{"workstation":{}},"user":"alice"} `) ||
		!strings.Contains(wrote[1], `--argstr host {"git":{"author":"alice"},"keyboards":{}} `) {
		t.Errorf("Prepare() wrote and checked %q", wrote)
	}
	for _, name := range []string{hostNix, aliceNix} {
		if content := read(t, filepath.Join(paths.Working, name)); content !=
			header("")+"{ written = true; }\n" {
			t.Errorf("%s is %q", name, content)
		}
	}
}

func TestPrepareRefusesANewPersonWithTheNameOfAFolder(t *testing.T) {
	t.Parallel()

	for name, content := range map[string]string{
		"it is empty": "nobody", "they are invented": personFile, "they are real": personFile,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			write(t, filepath.Join(carried(paths), peopleFolder, "luke", content), name)
			fake.answers[readNix+"they are invented"] = `{"placeholder": true}`
			fake.answers[readNix+"they are real"] = `{}`
			human.chooses, human.word = theLast, "luke"
			prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
			told := "there is already a person with this name"
			if prepareErr == nil || !strings.Contains(prepareErr.Error(), told) {
				t.Errorf("Prepare() = %v, want it to refuse luke", prepareErr)
			}
		})
	}
}

func TestPrepareWritesWhatAnotherMachineOfThePersonHas(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostNix), "begun")
	write(t, filepath.Join(carried(paths), peopleFolder, "vader", personFile), "the person")
	fake.answers[readNix+"begun"] = `{"role": {"workstation": {}}, "user": "vader"}`
	fake.answers[readNix+"the person"] = `{"git": {"author": "Vader"}, "keyboards": {}}`
	human.word = ""
	started := workstations(fake, human, paths)
	started.image.Schema.Fields["timeZone"] = &schema.Field{Kind: schema.Text}
	started.image.Choices = interview.Choices{
		"vader": {{Answers: map[string]string{"timeZone": "UTC"}}},
	}
	prepareErr := started.Prepare(t.Context(), "trial")
	want := `{"role":{"workstation":{}},"timeZone":"UTC","user":"vader"} `
	if ran := strings.Join(fake.ran, "\n"); prepareErr != nil || !strings.Contains(ran, want) {
		t.Errorf("Prepare() = %v after %q, want one with %s", prepareErr, ran, want)
	}
}

func TestPrepareStopsAtSomeoneItCannotRead(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	first := 0
	human.picks = &first
	vader := path.Join(peopleFolder, "vader", personFile)
	write(t, filepath.Join(carried(paths), vader), "broken")
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if !errors.Is(prepareErr, errProgram) || !strings.Contains(prepareErr.Error(), vader) {
		t.Errorf("Prepare() = %v, want it to name %s", prepareErr, vader)
	}
	if want := []string{"workstation"}; !slices.Equal(human.offered, want) {
		t.Errorf("Prepare() went on, and offered %q", human.offered)
	}
}

func TestRealPeopleHaveTheirKeysAndNobodyInvented(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	for name, answered := range map[string]string{
		"alice": `{"sshKeys": {"laptop": "ssh-ed25519 AAAA", "phone": "ssh-ed25519 BBBB"}}`,
		"bob":   `{}`,
		"luke":  `{"placeholder": true, "sshKeys": {"laptop": "ssh-ed25519 AAAA"}}`,
	} {
		write(t, filepath.Join(paths.Working, peopleFolder, name, personFile), "of "+name)
		fake.answers[readNix+"of "+name] = answered
	}
	todo := &job{
		Installation: installer(fake, human, paths), repository: openRoot(t, paths.Working),
	}
	people, readErr := todo.realPeople(t.Context(), []string{"alice", "bob", "luke", "new"})
	want := []interview.Person{
		{Name: "alice", Keys: map[string]string{
			"laptop": "ssh-ed25519 AAAA", "phone": "ssh-ed25519 BBBB",
		}},
		{Name: "bob", Keys: make(map[string]string)},
		{Name: "new", Keys: make(map[string]string)},
	}
	if readErr != nil || !reflect.DeepEqual(people, want) {
		t.Errorf("realPeople() = %v, %v, want %v", people, readErr, want)
	}
}

func TestPrepareReadsNoOtherHost(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostNix), "the host")
	write(t, filepath.Join(carried(paths), hostsFolder, "desk", hostFile), "broken")
	write(t, filepath.Join(carried(paths), aliceNix), "the person")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {}}}`
	fake.answers[readNix+"the person"] = `{"git": {"author": "Alice Rossi"}, "keyboards": {}}`
	second := 1
	human.picks = &second
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Errorf("Prepare() = %v, want it to leave the other host alone", prepareErr)
	}
}

func TestPrepareRefusesANameThatItsFolderLacks(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	first := 0
	human.picks, human.word = &first, "alice"
	started := workstations(fake, human, paths)
	started.image.Folders = map[string]string{"user": t.TempDir()}
	prepareErr := started.Prepare(t.Context(), "trial")
	if prepareErr == nil || !strings.Contains(prepareErr.Error(), "nothing with this name") {
		t.Errorf("Prepare() = %v, want it to refuse alice", prepareErr)
	}
}

func TestPrepareAsksOnlyForThePersonThatAStoppedRunLeftOut(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostNix), "the host")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {}}, "user": "alice"}`
	human.word = "Alice Rossi"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	if host := read(t, filepath.Join(paths.Working, hostNix)); host != "the host" {
		t.Errorf("the host file is now %q", host)
	}
	if content := read(t, filepath.Join(paths.Working, aliceNix)); content !=
		header("")+"{ written = true; }\n" {
		t.Errorf("the file of the person is %q", content)
	}
	if !slices.Contains(human.said, "\n"+aliceNix+" is new.") {
		t.Errorf("Prepare() does not say that the person is new: %q", human.said)
	}
}

func TestPrepareKeepsAPersonWhoIsThere(t *testing.T) {
	t.Parallel()

	for name, answered := range map[string]struct{ host, person string }{
		"on a workstation, who is complete": {
			host:   `{"role": {"workstation": {}}, "user": "alice"}`,
			person: `{"git": {"author": "Alice Rossi"}, "keyboards": {"k3": "de"}}`,
		},
		"on a server, who states only a key": {
			host:   `{"role": {"server": {}}, "user": "alice"}`,
			person: `{"sshKeys": {"laptop": "ssh-ed25519 AAAA"}}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			write(t, filepath.Join(carried(paths), hostNix), "the host")
			write(t, filepath.Join(carried(paths), aliceNix), "the person")
			fake.answers[readNix+"the host"] = answered.host
			fake.answers[readNix+"the person"] = answered.person
			maps.Copy((&attempt{paths: paths}).system(t), wiredCards())
			started := workstations(fake, human, paths)
			started.image.Schema.Fields["role"].Fields["server"] = &schema.Field{Kind: schema.Group}
			prepareErr := started.Prepare(t.Context(), "trial")
			if prepareErr != nil {
				t.Fatal(prepareErr)
			}

			if content := read(t, filepath.Join(paths.Working, aliceNix)); content != "the person" {
				t.Errorf("the file of the person is now %q", content)
			}
			if said := strings.Join(human.said, "\n"); strings.Contains(said, "Answer: ") {
				t.Errorf("Prepare() asked something: %q", said)
			}
		})
	}
}

func TestPrepareCompletesAPersonWhoLacksSomething(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostNix), "the host")
	write(t, filepath.Join(carried(paths), aliceNix), "# kept\n\nthe person")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {}}, "user": "alice"}`
	fake.answers[readNix+"# kept"] = `{"keyboards": {"k3": "de"}}`
	human.word = "Alice Rossi"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	if !slices.ContainsFunc(fake.ran, func(run string) bool {
		return strings.Contains(
			run, `--argstr host {"git":{"author":"Alice Rossi"},"keyboards":{"k3":"de"}} `,
		)
	}) {
		t.Errorf("Prepare() did not write what the person had: %q", fake.ran)
	}
	if content := read(t, filepath.Join(paths.Working, aliceNix)); content !=
		"# kept\n\n{ written = true; }\n" {
		t.Errorf("the file of the person is %q", content)
	}
}

// The layout of a server is the one answer that Go writes in an order that is not that of the
// names,
// which Nix gives back in order.
func TestTheAnswersOfEachKindOfHostReadBackTheSame(t *testing.T) {
	t.Parallel()

	quick, slow := madeDisk("nvme", "quick", 500), madeDisk("ssd", "slow", 120)
	bulk, other := madeDisk("hdd", "bulk", 8000), madeDisk("hdd", "other", 8000)
	kinds := map[string]map[string]any{
		"cloud": {"role": map[string]any{"cloud": map[string]any{"disk": serverPlace}}},
		"workstation": {"role": map[string]any{"workstation": map[string]any{
			"battery": nil, "disks": map[string]any{"bulk": nil, "main": map[string]any{
				"device": quick.Link(), "holds": []string{"vms"},
			}}, "hibernation": true, "wifi": make([]any, 0),
		}}, "timeZone": "Europe/Zurich", "user": "alice"},
		"person": {"git": map[string]any{"author": "Al \"q\" ${x}", "email": "a@b.c"}},
	}
	for name, disks := range map[string][]machine.Disk{
		"one disk": {slow}, "a fast one and a slow one": {quick, slow},
		"a fast one and a large one": {quick, bulk}, "two large ones": {bulk, other},
		"four": {quick, slow, bulk, other},
	} {
		for number, way := range layout.Ways(disks) {
			kinds[fmt.Sprintf("%s, %d", name, number)] = map[string]any{
				"role":     map[string]any{"server": map[string]any{"disks": way}},
				"timeZone": "Europe/Zurich", "user": "alice",
			}
		}
	}

	for name, answers := range kinds {
		fake, human, paths := trial(t)
		todo := &job{Installation: workstations(fake, human, paths)}
		if text, encodeErr := todo.encodeAnswers(t.Context(), answers); encodeErr != nil ||
			text != writtenText {
			t.Errorf("of %s, encodeAnswers() = %q, %v", name, text, encodeErr)
		}
	}
}

func TestTheAnswerThatNixReadsOtherwiseIsNamed(t *testing.T) {
	t.Parallel()

	answers := map[string]any{"role": map[string]any{"server": map[string]any{
		"disks": layout.Ways([]machine.Disk{madeDisk("ssd", "slow", 120)})[0],
	}}, "user": "alice"}
	encoded, encodeErr := json.Marshal(answers)
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	for before, change := range map[string][2]string{
		`"set":"fast"`:    {`"set":"none"`, "role.server.disks.disks"},
		`"partner":null,`: {"", "role.server.disks.partner"},
		`"user":"alice"`:  {`"user":"alice","new":1`, "new"},
		`"systemSize":24576`: {
			`"systemSize":24577`, "role.server.disks.systemSize",
		},
	} {
		fake, human, paths := trial(t)
		fake.rereads = strings.Replace(string(encoded), before, change[0], 1)
		if fake.rereads == string(encoded) {
			t.Fatalf("no %s in %s", before, encoded)
		}
		todo := &job{Installation: workstations(fake, human, paths)}
		_, otherErr := todo.encodeAnswers(t.Context(), answers)
		if !errors.Is(otherErr, errOtherText) ||
			!strings.HasSuffix(otherErr.Error(), "another one for "+change[1]) {
			t.Errorf("with %q, encodeAnswers() = %v, want %s named", change[0], otherErr, change[1])
		}
	}
}

func TestPrepareWritesNoFileThatReadsOtherwise(t *testing.T) {
	t.Parallel()

	for reread, want := range map[string]error{
		`{"git": {"author": "Alice Ros"}, "keyboards": {"k3": "de"}}`: errOtherText,
		`{"git": {"author": "Alice Rossi"}}`:                          errOtherText,
		"no answer":                                                   errProgram,
	} {
		fake, human, paths := trial(t)
		write(t, filepath.Join(carried(paths), hostNix), "the host")
		write(t, filepath.Join(carried(paths), aliceNix), "# kept\n\nthe person")
		fake.answers[readNix+"the host"] = `{"role": {"workstation": {}}, "user": "alice"}`
		fake.answers[readNix+"# kept"] = `{"keyboards": {"k3": "de"}}`
		human.word = "Alice Rossi"
		fake.rereads = reread
		if errors.Is(want, errProgram) {
			fake.refusing = readNix + writtenText
		}
		prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
		if !errors.Is(prepareErr, want) {
			t.Errorf("read back as %s, Prepare() = %v, want %v", reread, prepareErr, want)
		}
		if content := read(t, filepath.Join(paths.Working, aliceNix)); content !=
			"# kept\n\nthe person" {
			t.Errorf("read back as %s, the file of the person is %q", reread, content)
		}
	}
}

func TestPrepareStopsAtAPersonItCannotRead(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostNix), "the host")
	write(t, filepath.Join(carried(paths), aliceNix), "broken")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {}}, "user": "alice"}`
	human.word = "Alice Rossi"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if !errors.Is(prepareErr, errProgram) || !strings.Contains(prepareErr.Error(), aliceNix) {
		t.Fatalf("Prepare() = %v, want it to name %s", prepareErr, aliceNix)
	}
	if content := read(t, filepath.Join(paths.Working, aliceNix)); content != "broken" {
		t.Errorf("the file of the person is now %q", content)
	}
}

func TestPrepareStopsWhenItCannotReadTheFolderOrTheFileOfAPerson(t *testing.T) {
	t.Parallel()

	for unreadable, host := range map[string]string{
		peopleFolder:         `{"role": {"server": {}}}`,
		aliceNix + "/folder": `{"role": {"workstation": {}}, "user": "alice"}`,
	} {
		t.Run(unreadable, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			write(t, filepath.Join(carried(paths), hostNix), "the host")
			write(t, filepath.Join(carried(paths), unreadable), "")
			fake.answers[readNix+"the host"] = host
			prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
			var pathErr *fs.PathError
			if !errors.As(prepareErr, &pathErr) || strings.HasPrefix(pathErr.Op, "mkdir") {
				t.Errorf("Prepare() = %v, want it to stop at %s", prepareErr, unreadable)
			}
		})
	}
}

func TestThePlanReadsTheNamesThatNixGives(t *testing.T) {
	t.Parallel()

	_, body, found := strings.Cut(planExpression, "\nin\n")
	if !found {
		t.Fatal("nix/plan.nix has no body")
	}
	matches := regexp.MustCompile(`(?m)^ {2}(\w+) =`).FindAllStringSubmatch(body, -1)
	given := make([]string, 0, len(matches))
	for _, match := range matches {
		given = append(given, match[1])
	}

	fields := reflect.TypeFor[plan]()
	read := make([]string, 0, fields.NumField())
	for field := range fields.Fields() {
		read = append(read, field.Tag.Get("json"))
	}

	slices.Sort(given)
	slices.Sort(read)
	if !slices.Equal(given, read) {
		t.Errorf("nix/plan.nix gives %q, the plan reads %q", given, read)
	}
}

func TestHeaderGivesALicenseToANewFile(t *testing.T) {
	t.Parallel()

	lines := strings.Split(header(""), "\n")
	if len(lines) != 5 || lines[1] != "#" || lines[3] != "" {
		t.Fatalf("header() = %q", lines)
	}
	for _, position := range []int{0, 2} {
		if !strings.HasPrefix(lines[position], "# SPDX-") {
			t.Errorf("header() = %q", lines)
		}
	}
}

func openRoot(t *testing.T, folder string) *os.Root {
	t.Helper()

	root, openErr := os.OpenRoot(folder)
	if openErr != nil {
		t.Fatal(openErr)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	return root
}

func theLast(_ string, options []string) int {
	return len(options) - 1
}

func madeDisk(kind, name string, gigabytes uint64) machine.Disk {
	return machine.Disk{
		Details: &machine.Details{}, Type: kind, Sector: sector, Size: gigabytes * 1_000_000_000,
		Links: []string{"/dev/disk/by-id/" + name},
	}
}
