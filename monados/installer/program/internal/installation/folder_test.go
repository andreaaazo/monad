// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package installation

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	halfOfAlice = "half of the person"
	mailOfAlice = "people/alice/deep/mail.sops.json"
	bringBack   = `
  cp --recursive --update=none <the other folder>/. /persist/monad
That leaves the secrets of the ISO as they are. The ones of the other folder are newer, unless
it is a copy older than this ISO: bring them over those with
  cd <the other folder>
  find people -name '*.sops.json' -exec cp --parents --target-directory=/persist/monad {} +`
)

func TestInstallSaysHowTheNewerSecretsComeBack(t *testing.T) {
	t.Parallel()

	if said, _ := installWithASecret(t); !strings.HasSuffix(said, bringBack) {
		t.Errorf("the last message is %q, want at its end %q", said, bringBack)
	}
}

func TestTheCommandsItSaysBringTheFolderBack(t *testing.T) {
	t.Parallel()

	_, here := installWithASecret(t)
	completed := read(t, filepath.Join(here, aliceNix))
	if completed == halfOfAlice {
		t.Fatal("the installer did not complete the person")
	}
	other := t.TempDir()
	wanted := make(map[string]string)
	for _, name := range []string{
		"hosts/attic/host.nix", "people/alice/owner.pub",
		"people/alice/wifi.sops.json", mailOfAlice,
	} {
		wanted[name] = "of the folder"
		write(t, filepath.Join(other, name), wanted[name])
	}
	write(t, filepath.Join(other, aliceNix), halfOfAlice)
	wanted[aliceNix] = completed
	past := time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC)
	if ageErr := os.Chtimes(filepath.Join(other, mailOfAlice), past, past); ageErr != nil {
		t.Fatal(ageErr)
	}

	typeCommands(t, strings.NewReplacer(
		"<the other folder>", other, "/persist/monad", here,
	).Replace(bringBack))
	for name, want := range wanted {
		if content := read(t, filepath.Join(here, name)); content != want {
			t.Errorf("%s is %q, want %q", name, content, want)
		}
	}
}

func TestAFolderThatCannotBeReadStopsTheSearchOfItsSecrets(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	if closeErr := os.Mkdir(filepath.Join(folder, "closed"), 0); closeErr != nil {
		t.Fatal(closeErr)
	}
	findErr := (&job{repository: openRoot(t, folder)}).findSecrets(t.Context())
	if !errors.Is(findErr, fs.ErrPermission) {
		t.Errorf("findSecrets() = %v, want it to stop", findErr)
	}
}

func installWithASecret(t *testing.T) (said, folder string) {
	t.Helper()

	fake, human, paths := trial(t)
	write(t, filepath.Join(carried(paths), hostNix), "the host")
	write(t, filepath.Join(carried(paths), aliceNix), halfOfAlice)
	write(t, filepath.Join(carried(paths), mailOfAlice), "of the ISO")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {}}, "user": "alice"}`
	fake.answers[readNix+halfOfAlice] = `{}`

	erase := human.word
	human.word = "Alice Rossi"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	human.word = erase
	completed := read(t, filepath.Join(paths.Working, aliceNix))
	fake.answers[readNix+completed] = `{"git": {"author": "Alice Rossi"}}`
	installErr := workstations(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	return human.said[len(human.said)-1], paths.Target + "/persist/monad"
}

func typeCommands(t *testing.T, message string) {
	t.Helper()

	typed := []string{"set -e"}
	for line := range strings.Lines(message) {
		if command, isCommand := strings.CutPrefix(line, "  "); isCommand {
			typed = append(typed, command)
		}
	}
	//nolint:gosec // The commands are the ones that the message prints.
	shell := exec.CommandContext(t.Context(), "sh", "-c", strings.Join(typed, "\n"))
	if printed, runErr := shell.CombinedOutput(); runErr != nil {
		t.Fatalf("%q: %s%v", typed, printed, runErr)
	}
}
