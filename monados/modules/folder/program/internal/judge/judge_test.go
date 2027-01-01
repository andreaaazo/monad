// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package judge_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestAsksNixForEachMachine is each word that Nix gets, as a literal.
func TestAsksNixForEachMachine(t *testing.T) {
	t.Parallel()

	nix, said := stand(t, `case "$*" in *attrNames*) echo '["bed","desk"]' ;; `+
		`*.bed.*) echo /nix/store/1-bed ;; *) echo /nix/store/2-desk ;; esac`)
	made, err := nix.Makes(t.Context(), "/some/copy")
	want := map[string]string{"bed": "/nix/store/1-bed", "desk": "/nix/store/2-desk"}
	if err != nil || !maps.Equal(made, want) {
		t.Fatalf("the machines are %v, not %v: %v", made, want, err)
	}
	const always = "--extra-experimental-features nix-command flakes eval --read-only " +
		"--no-update-lock-file --no-eval-cache "
	system := ".config.system.build.toplevel\n"
	words := always + "--json path:/some/copy#nixosConfigurations --apply builtins.attrNames\n" +
		always + "--raw path:/some/copy#nixosConfigurations.bed" + system +
		always + "--raw path:/some/copy#nixosConfigurations.desk" + system
	if typed := said(); typed != words {
		t.Fatalf("Nix was asked\n%s\nnot\n%s", typed, words)
	}
}

// TestReadsTheFolderAlone is the true Nix on a folder that names another one, which its lock
// does not hold.
func TestReadsTheFolderAlone(t *testing.T) {
	t.Parallel()

	other, folder := t.TempDir(), t.TempDir()
	flake := `{
  inputs.seen = { url = "path:` + other + `"; flake = false; };
  outputs = { seen, ... }: {
    nixosConfigurations.bed.config.system.build.toplevel.outPath =
      builtins.readFile (seen + "/said");
  };
}`
	err := errors.Join(
		os.WriteFile(filepath.Join(other, "said"), []byte("read"), 0o600),
		os.WriteFile(filepath.Join(folder, "flake.nix"), []byte(flake), 0o600),
	)
	if err != nil {
		t.Fatal(err)
	}
	nix := &judge.Judge{Home: t.TempDir(), Nix: trial.Nix(t)}
	made, err := nix.Makes(t.Context(), folder)
	const want = "the folder does not evaluate: flake.lock does not match flake.nix"
	if !errors.Is(err, judge.ErrMachine) || err.Error() != want {
		t.Fatalf("it makes %v, and says %v", made, err)
	}
	if _, err = os.Stat(filepath.Join(folder, "flake.lock")); err == nil {
		t.Fatal("it wrote a lock")
	}
}

// TestSaysWhatASwitchBuilds is the true Nix on machines that say one thing of themselves and are
// built as another, or as more than one.
func TestSaysWhatASwitchBuilds(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	err := os.WriteFile(filepath.Join(folder, "flake.nix"), []byte(`{
  outputs = _: let
    makes = name: more: derivation ({
      inherit name; builder = "/bin/sh"; system = "x86_64-linux";
    } // more);
    runs = makes "runs" { };
  in {
    nixosConfigurations = builtins.mapAttrs (_: made: { config.system.build.toplevel = made; }) {
      bed = runs;
      desk = makes "another" { } // {
        outPath = builtins.unsafeDiscardStringContext runs.outPath;
      };
      lamp = makes (import (makes "built" { })) { };
      mute = builtins.trace "cannot connect to socket" (makes (import (makes "built" { })) { });
      sofa = makes "two" { outputs = [ "out" "more" ]; } // {
        meta.outputsToInstall = [ "out" "more" ];
      };
    };
  };
}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	nix := &judge.Judge{Home: t.TempDir(), Nix: trial.Nix(t)}
	for machine, want := range map[string]string{"bed": "-runs", "desk": "-another"} {
		if built, buildErr := nix.Builds(t.Context(), folder, machine); buildErr != nil ||
			!strings.HasSuffix(built, want) {
			t.Errorf("of %s it says %q: %v", machine, built, buildErr)
		}
	}
	for machine, want := range map[string]string{
		"lamp":   "'allow-import-from-derivation' is disabled",
		"mute":   "mute does not evaluate: ",
		"nobody": "nobody does not evaluate: ",
		"sofa":   "sofa does not evaluate: it is no one system",
	} {
		if built, buildErr := nix.Builds(t.Context(), folder, machine); buildErr == nil ||
			!errors.Is(buildErr, judge.ErrMachine) || !strings.Contains(buildErr.Error(), want) {
			t.Errorf("of %s it says %q: %v", machine, built, buildErr)
		}
	}
}

// TestTakesASystemByItsPlace is a machine that is a system of the store, and no derivation.
func TestTakesASystemByItsPlace(t *testing.T) {
	t.Parallel()

	nix, said := stand(t, `echo '["/nix/store/1-bed"]'`)
	built, err := nix.Builds(t.Context(), "/some/copy", "bed")
	if err != nil || built != "/nix/store/1-bed" {
		t.Fatalf("it says %q: %v", built, err)
	}
	const words = "--extra-experimental-features nix-command flakes build --dry-run --no-link " +
		"--option allow-import-from-derivation false --option substitute false " +
		"--no-update-lock-file --no-eval-cache --json " +
		"path:/some/copy#nixosConfigurations.bed.config.system.build.toplevel\n"
	if typed := said(); typed != words {
		t.Errorf("Nix was asked %q", typed)
	}
}

// TestSaysWhatIsWrong is what Nix 2.35 prints for each fault, and the line that the owner reads.
func TestSaysWhatIsWrong(t *testing.T) {
	t.Parallel()

	for said, want := range map[string]string{
		`error: syntax error, unexpected ';'
       at /nix/store/crjcjq5k6v05cm63h55hjqdg7ixvzmrl-source/flake.nix:1:48:
            1| { outputs = _: { nixosConfigurations.a = { b = ; }; }; }
             |                                                ^
            2|`: "error: syntax error, unexpected ';' at flake.nix:1:48:",
		`error:
       … while calling the 'throw' builtin
         at /nix/store/f3zh1ip1yl17xs6najxrf46fpnqgnp5h-source/flake.nix:1:103:
            1| { outputs = _: { t = throw "Failed assertions:\n- one\n- two"; }; }
             |                      ^
            2|

       error: Failed assertions:
       - one
       - two`: "error: Failed assertions: - one - two",
		"error: " + strings.Repeat("x", 500): "error: " + strings.Repeat("x", 393),
	} {
		nix, _ := stand(t, `case "$*" in *attrNames*) echo '["bed"]' ;; *) cat >&2 <<'END'
`+said+`
END
exit 1 ;; esac`)
		_, err := nix.Makes(t.Context(), "/x")
		if !errors.Is(err, judge.ErrMachine) || err.Error() != "bed does not evaluate: "+want {
			t.Errorf("it says %v", err)
		}
	}
}

// TestGivesNoVerdictWithoutAnAnswer is a Nix with no network, and one that cannot work for now.
func TestGivesNoVerdictWithoutAnAnswer(t *testing.T) {
	t.Parallel()

	for said, want := range map[string]error{
		"Could not resolve host: github.com":                                       judge.ErrFetch,
		"cannot connect to socket at '/nix/var/nix/daemon-socket/socket': refused": judge.ErrLater,
		"cannot open connection: Couldn't connect to server":                       judge.ErrFetch,
		"unable to download 'https://x': HTTP error 503":                           judge.ErrFetch,
		"writing to file: No space left on device":                                 judge.ErrLater,
	} {
		nix, _ := stand(t, `echo "error: `+said+`" >&2; exit 1`)
		_, err := nix.Makes(t.Context(), "/x")
		if !errors.Is(err, want) || !judge.IsLater(err) || errors.Is(err, judge.ErrMachine) {
			t.Errorf("%s: %v", said, err)
		}
	}
}

// TestGivesNoVerdictOfANixThatEnds is one that was stopped, that ends by itself otherwise, or that
// is not there.
func TestGivesNoVerdictOfANixThatEnds(t *testing.T) {
	t.Parallel()

	for _, end := range []string{"kill -TERM $$", "kill -KILL $$", "exit 2"} {
		nix, _ := stand(t, end)
		if _, err := nix.Makes(t.Context(), "/x"); err == nil || errors.Is(err, judge.ErrMachine) {
			t.Errorf("%s: %v", end, err)
		}
	}
	missing := &judge.Judge{Nix: filepath.Join(t.TempDir(), "nix")}
	if _, err := missing.Makes(t.Context(), "/x"); err == nil || errors.Is(err, judge.ErrMachine) {
		t.Errorf("without Nix: %v", err)
	}
}

// TestKeepsTheSystemOfTheProfile is the end of the links of a switch.
func TestKeepsTheSystemOfTheProfile(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	system := filepath.Join(folder, "1-system")
	profile := filepath.Join(folder, "system")
	err := errors.Join(os.Mkdir(system, 0o700), os.Symlink("1-system", profile+"-7-link"),
		os.Symlink("system-7-link", profile))
	if err != nil {
		t.Fatal(err)
	}
	end, err := filepath.EvalSymlinks(system)
	if err != nil {
		t.Fatal(err)
	}
	if kept, keptErr := (&judge.Judge{Kept: profile}).Keeps(); keptErr != nil || kept != end {
		t.Fatalf("it keeps %s, not %s: %v", kept, end, keptErr)
	}
	if _, err = (&judge.Judge{Kept: folder + "/none"}).Keeps(); err == nil {
		t.Fatal("a machine that keeps no system says nothing")
	}
}

// stand is a judge whose Nix is a story, and the words that it got.
func stand(t *testing.T, story string) (nix *judge.Judge, said func() string) {
	t.Helper()

	log := filepath.Join(t.TempDir(), "log")
	file := trial.Stand(t, "nix", "../trial/testdata/stand", "echo \"$*\" >>"+log+"\n"+story+"\n")

	return &judge.Judge{Home: filepath.Dir(file), Nix: file}, func() string {
		words, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}

		return string(words)
	}
}
