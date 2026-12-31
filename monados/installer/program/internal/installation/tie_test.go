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
	"regexp"
	"strings"
	"testing"
)

func TestTheStepsOfTheTieMakeTheCopyAWholeClone(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	origin := paths.Target + ".origin"
	fake.watch = func(run string) {
		if strings.HasPrefix(run, "git ") {
			inBash(t, origin, "", run)
		}
	}
	installation := installer(fake, human, paths)
	installation.image.Revision = release(t, origin, filepath.Dir(carried(paths)))
	if installErr := installation.Install(t.Context(), "trial"); installErr != nil {
		t.Fatal(installErr)
	}

	copied := paths.Target + "/persist/monad"
	if _, statErr := os.Stat(copied + "/notes"); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("the ISO carries what its steps should bring: %v", statErr)
	}
	said := human.said[len(human.said)-1]
	steps := strings.Join(regexp.MustCompile(`(?m)^ {2}.*\n`).FindAllString(said, -1), "")
	inBash(t, origin, "", strings.Replace(steps, "/persist/monad", copied, 1))

	want := `## main...origin/main [behind 1]
 M monados/hosts/trial/facter.json
 D monados/people/old/person.nix
?? monados/hosts/trial/host.nix
?? monados/hosts/trial/key.pub
`
	status := inBash(t, origin, copied, "git status --branch --short --untracked-files=all")
	if status != want {
		t.Errorf("git status says %q, want %q", status, want)
	}
	if content := read(t, copied+"/notes/image.png"); content != "image" {
		t.Errorf("the file that the ISO lacks is %q", content)
	}
}

func inBash(t *testing.T, origin, folder, steps string) string {
	t.Helper()

	//nolint:gosec // The steps are the ones the installer runs and prints.
	shell := exec.CommandContext(
		t.Context(), "bash", "-o", "errexit", "-o", "pipefail", "-c", steps,
	)
	shell.Dir = folder
	shell.Env = []string{
		"GIT_AUTHOR_EMAIL=alice@example.com",
		"GIT_AUTHOR_NAME=alice",
		"GIT_COMMITTER_EMAIL=alice@example.com",
		"GIT_COMMITTER_NAME=alice",
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_KEY_0=url." + origin + ".insteadOf",
		"GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_CONFIG_VALUE_0=https://github.com/alice/monad.git",
		"PATH=" + os.Getenv("PATH"),
		"XDG_CONFIG_HOME=/dev/null",
	}
	said, runErr := shell.CombinedOutput()
	if runErr != nil {
		t.Fatalf("%s: %v\n%s", steps, runErr, said)
	}

	return string(said)
}

func release(t *testing.T, origin, iso string) string {
	t.Helper()

	for name, content := range map[string]string{
		"monados/people/old/person.nix": "{ }\n",
		"notes/.gitattributes":          "* export-ignore\n",
		"notes/image.png":               "image",
	} {
		write(t, filepath.Join(origin, name), content)
	}
	for name, content := range map[string]string{
		"monados/hosts/trial/facter.json": "{}\n",
		"monados/flake.nix":               "the flake",
	} {
		write(t, filepath.Join(origin, name), content)
		write(t, filepath.Join(iso, name), content)
	}
	inBash(t, origin, origin, "git init --quiet --initial-branch=main")
	inBash(t, origin, origin, "git add . && git commit --quiet --message=released")
	released := strings.TrimSpace(inBash(t, origin, origin, "git rev-parse HEAD"))
	inBash(t, origin, origin, "git commit --quiet --allow-empty --message=later")

	return released
}
