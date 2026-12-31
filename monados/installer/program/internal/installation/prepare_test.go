// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"errors"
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
	write(t, filepath.Join(paths.Working+".iso", hostKey), "age1pq1kept\n")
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
	write(t, paths.Working+"/monados/hosts/trial/facter.json",
		`{"hardware": {"cpu": [{"model": 1, "model_name": "Slow"}], "disk": [{"model": "Old"}]}}`)
	write(t, filepath.Join(paths.Working, redactFile), "report: report")
	fake.answers["nix-instantiate"] = `{"stateVersion": "26.11"}`
	fake.unknown = `"owner", "wwid"`

	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	if host := read(t, filepath.Join(paths.Working, hostNix)); host != kept {
		t.Errorf("the host file is now %q", host)
	}
	wrote := read(t, paths.Working+"/monados/hosts/trial/facter.json")
	if strings.Contains(wrote, serial) {
		t.Errorf("Prepare() wrote what the filter drops: %s", wrote)
	}
	said := strings.Join(human.said, "\n")
	for _, change := range []string{
		"- cpu: Slow", "- disk: Old", "+ cpu: New", "+ disk: Fast",
		"Left out of facter.json, because monados/contracts/host/redact.nix does not know them: " +
			"owner, wwid. Judge each there.",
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
	people := filepath.Join(paths.Working+".iso", peopleFolder)
	write(t, filepath.Join(people, "vader", personFile), "the person")
	write(t, filepath.Join(people, "luke", personFile), "invented")
	write(t, filepath.Join(people, "nobody"), "")
	fake.answers[readNix+"the person"] = `{}`
	fake.answers[readNix+"invented"] = `{"placeholder": true}`
	first := 0
	human.picks, human.word = &first, "alice"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	if want := []string{"someone new", "vader"}; !slices.Equal(human.offered, want) {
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

func TestPrepareStopsAtSomeoneItCannotRead(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	first := 0
	human.picks = &first
	vader := path.Join(peopleFolder, "vader", personFile)
	write(t, filepath.Join(paths.Working+".iso", vader), "broken")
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

func TestPrepareOffersTheRepositoriesOfTheOtherHostsOfThePerson(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	for name, answered := range map[string]string{
		"attic":  `{"repository": "bob/monad", "role": {"workstation": {}}, "user": "bob"}`,
		"closet": `{"repository": "alice/server", "role": {"server": {}}, "user": "alice"}`,
		"desk":   `{"repository": "alice/monad", "role": {"workstation": {}}, "user": "alice"}`,
		"lab":    `{"repository": "alice/older", "role": {"workstation": {}}, "user": "alice"}`,
		"trial":  `{"role": {"workstation": {}}, "user": "alice"}`,
	} {
		write(t, filepath.Join(paths.Working+".iso", hostsFolder, name, hostFile), "of "+name)
		fake.answers[readNix+"of "+name] = answered
	}
	write(t, filepath.Join(paths.Working+".iso", hostsFolder, "empty", "facter.json"), "{}")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "the person")
	fake.answers[readNix+"the person"] = `{"git": {"author": "Alice Rossi"}, "keyboards": {}}`
	last := 3
	human.picks = &last
	prepareErr := tied(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	want := []string{
		"another one", "alice/server, used by closet", "alice/monad, used by desk",
		"alice/older, used by lab",
	}
	if !slices.Equal(human.offered, want) {
		t.Errorf("Prepare() offered %q, want %q", human.offered, want)
	}
	if !slices.ContainsFunc(fake.ran, func(run string) bool {
		return strings.Contains(run, `--argstr host `+
			`{"repository":"alice/older","role":{"workstation":{}},"user":"alice"} `)
	}) {
		t.Errorf("Prepare() did not write the repository that was chosen: %q", fake.ran)
	}
}

func TestPrepareStopsAtAnotherHostItCannotRead(t *testing.T) {
	t.Parallel()

	other := path.Join(hostsFolder, "desk", hostFile)
	for name, unreadable := range map[string]string{
		"it is not Nix":  other,
		"it is a folder": path.Join(other, "folder"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
			write(t, filepath.Join(paths.Working+".iso", unreadable), "broken")
			fake.answers[readNix+"the host"] = `{"role": {"workstation": {}}, "user": "alice"}`
			prepareErr := tied(fake, human, paths).Prepare(t.Context(), "trial")
			if prepareErr == nil || !strings.Contains(prepareErr.Error(), other) {
				t.Errorf("Prepare() = %v, want it to name %s", prepareErr, other)
			}
			if said := strings.Join(human.said, "\n"); strings.Contains(said, "Answer: ") {
				t.Errorf("Prepare() asked something: %q", said)
			}
		})
	}
}

func TestTheOtherHostsAreNotOfferedWhenTheirFolderCannotBeRead(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	write(t, filepath.Join(folder, hostsFolder), "not a folder")
	hosts, listErr := (&job{repository: openRoot(t, folder)}).hostsOf(t.Context(), "alice")
	if listErr == nil {
		t.Errorf("hostsOf() = %v, want it to stop at %s", hosts, hostsFolder)
	}
}

func TestPrepareReadsNoOtherHostWhenNothingIsMissing(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
	write(t, filepath.Join(paths.Working+".iso", hostsFolder, "desk", hostFile), "broken")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "the person")
	fake.answers[readNix+"the host"] = `{"repository": "alice/monad", ` +
		`"role": {"workstation": {}}, "user": "alice"}`
	fake.answers[readNix+"the person"] = `{"git": {"author": "Alice Rossi"}, "keyboards": {}}`
	prepareErr := tied(fake, human, paths).Prepare(t.Context(), "trial")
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
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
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
			write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
			write(t, filepath.Join(paths.Working+".iso", aliceNix), "the person")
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
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "# kept\n\nthe person")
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

func TestPrepareStopsAtAPersonItCannotRead(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "broken")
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
			write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
			write(t, filepath.Join(paths.Working+".iso", unreadable), "")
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

func tied(fake *programs, human *person, paths Paths) *Installation {
	started := workstations(fake, human, paths)
	started.image.Schema.Fields["repository"] = &schema.Field{Kind: schema.Text}

	return started
}
